// Comando coletor: baixa a lista de imóveis da Caixa de cada UF e guarda o arquivo bruto.
//
// É o primeiro passo do projeto. O histórico de preços só existe se a lista for guardada
// todos os dias, então este comando deve rodar uma vez por dia desde já, mesmo antes do
// resto do sistema existir.
//
// Uso:
//
//	go run ./cmd/coletor -contato voce@exemplo.com
//	go run ./cmd/coletor -contato voce@exemplo.com -ufs RJ,GO,SP
//
// Saída: dados/bruto/<UF>/<data>_Lista_imoveis_<UF>_<hash>.csv e dados/bruto/coletas.jsonl.
//
// Códigos de saída: 0 = tudo certo; 1 = alguma UF falhou; 2 = bloqueio (a coleta fica
// suspensa por 24 horas e não deve ser forçada).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"

	"imob/internal/caixa"
)

func main() {
	var (
		dir      = flag.String("dir", "dados/bruto", "pasta onde guardar os arquivos")
		ufsFlag  = flag.String("ufs", "", "UFs separadas por vírgula (padrão: todas as 27)")
		contact  = flag.String("contato", os.Getenv("IMOB_CONTATO"), "e-mail ou URL de contato do responsável pelo robô (obrigatório)")
		interval = flag.Duration("intervalo", 10*time.Second, "espera entre uma UF e a próxima (mínimo 5s)")
		base     = flag.String("base", caixa.BaseURL, "endereço base da lista (só mude em testes)")
	)
	flag.Parse()
	log.SetFlags(log.LstdFlags)

	if strings.TrimSpace(*contact) == "" {
		log.Fatal("informe -contato (ou a variável IMOB_CONTATO): o robô precisa se identificar")
	}
	if *interval < 5*time.Second {
		log.Fatal("-intervalo não pode ser menor que 5s")
	}

	ufs := caixa.UFs
	if *ufsFlag != "" {
		ufs = nil
		for _, uf := range strings.Split(*ufsFlag, ",") {
			uf = strings.ToUpper(strings.TrimSpace(uf))
			if !caixa.ValidUF(uf) {
				log.Fatalf("UF desconhecida: %q", uf)
			}
			ufs = append(ufs, uf)
		}
	}

	collector := &caixa.Collector{
		BaseURL:   *base,
		UserAgent: fmt.Sprintf("ImobBot/0.1 (coleta diaria da lista publica; contato: %s)", *contact),
		Dir:       *dir,
		Interval:  *interval,
		RetryWait: 30 * time.Second,
		Logf:      log.Printf,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	records, err := collector.Run(ctx, ufs)

	counts := map[string]int{}
	last := map[string]string{}
	for _, rec := range records {
		last[rec.UF] = rec.Status
	}
	for _, status := range last {
		counts[status]++
	}
	log.Printf("resumo: %d novas, %d sem alteração, %d com falha, %d bloqueadas (de %d UFs)",
		counts[caixa.StatusOK], counts[caixa.StatusUnchanged], counts[caixa.StatusFailed], counts[caixa.StatusBlocked], len(ufs))

	switch {
	case errors.Is(err, caixa.ErrBlocked):
		log.Printf("BLOQUEIO: %v", err)
		log.Print("Não tente de novo hoje, não troque de rede e não mude o robô. Veja docs/04-dados-caixa.md.")
		os.Exit(2)
	case err != nil:
		log.Printf("interrompido: %v", err)
		os.Exit(1)
	case counts[caixa.StatusFailed] > 0:
		os.Exit(1)
	}
}
