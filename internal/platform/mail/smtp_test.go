package mail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestAddress(t *testing.T) {
	cases := map[string]string{
		"Imob <robo@exemplo.com>": "robo@exemplo.com",
		"  robo@exemplo.com ":     "robo@exemplo.com",
	}
	for in, want := range cases {
		if got := address(in); got != want {
			t.Errorf("address(%q) = %q, esperado %q", in, got, want)
		}
	}
}

// Envio real para um Mailpit em contêiner, conferido pela API dele.
func TestSendToMailpit(t *testing.T) {
	if testing.Short() {
		t.Skip("teste de integração: precisa de Docker")
	}
	ctx := context.Background()
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "axllent/mailpit:v1.33.1",
			ExposedPorts: []string{"1025/tcp", "8025/tcp"},
			WaitingFor:   wait.ForHTTP("/api/v1/info").WithPort("8025/tcp").WithStartupTimeout(time.Minute),
		},
		Started: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { container.Terminate(context.Background()) })
	host, err := container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	smtpPort, _ := container.MappedPort(ctx, "1025/tcp")
	apiPort, _ := container.MappedPort(ctx, "8025/tcp")

	sender := NewSMTP(fmt.Sprintf("%s:%s", host, smtpPort.Port()), "", "", "Imob <robo@imob.local>")
	subject := "Imob: bloqueio da Caixa na coleta de SÃO PAULO"
	if err := sender.Send(ctx, []string{"equipe@imob.local"}, subject, "Linha um.\nAção: não force."); err != nil {
		t.Fatal(err)
	}

	resp, err := http.Get(fmt.Sprintf("http://%s:%s/api/v1/messages", host, apiPort.Port()))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var list struct {
		Messages []struct {
			Subject string
			Snippet string
			To      []struct{ Address string }
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Messages) != 1 {
		t.Fatalf("%d mensagens no Mailpit, esperado 1", len(list.Messages))
	}
	m := list.Messages[0]
	if m.Subject != subject || !strings.Contains(m.Snippet, "Ação: não force") || m.To[0].Address != "equipe@imob.local" {
		t.Errorf("mensagem = %+v", m)
	}
}
