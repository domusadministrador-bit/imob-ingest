import { useNavigate, useSearch } from "@tanstack/react-router";
import { ArrowLeft, Mail } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { InputOTP, InputOTPGroup, InputOTPSlot } from "@/components/ui/input-otp";
import { Label } from "@/components/ui/label";
import { AppBar } from "../shell/AppBar";
import { useRequestCode, useVerifyCode } from "./hooks";

// Entrar: e-mail, depois o código de 6 dígitos que chega por e-mail. Não há senha.
export function LoginPage() {
  const { volta } = useSearch({ from: "/entrar" });
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [step, setStep] = useState<"email" | "code">("email");
  const [code, setCode] = useState("");
  const request = useRequestCode();
  const verify = useVerifyCode();

  const send = () => request.mutate(email, { onSuccess: () => { setStep("code"); setCode(""); verify.reset(); } });
  const check = (value: string) =>
    verify.mutate({ email, code: value }, { onSuccess: () => navigate({ to: volta ?? "/salvos" }) });

  return (
    <div className="flex min-h-dvh flex-col bg-muted/40">
      <AppBar />
      <main className="flex flex-1 items-start justify-center px-4 py-12 sm:py-20">
        <Card className="w-full max-w-sm">
          {step === "email" ? (
            <>
              <CardHeader>
                <CardTitle className="text-xl">Entrar no Imob</CardTitle>
                <CardDescription>Para salvar imóveis e acompanhar mudanças. Mandamos um código para o seu e-mail; não há senha.</CardDescription>
              </CardHeader>
              <CardContent>
                <form className="flex flex-col gap-4" onSubmit={(e) => { e.preventDefault(); send(); }}>
                  <div className="flex flex-col gap-2">
                    <Label htmlFor="email">E-mail</Label>
                    <Input id="email" type="email" autoComplete="email" required autoFocus placeholder="voce@exemplo.com"
                      value={email} onChange={(e) => setEmail(e.target.value)} />
                  </div>
                  {request.error && <p className="text-sm text-destructive">{request.error.message}</p>}
                  <Button type="submit" disabled={request.isPending}>
                    <Mail />
                    {request.isPending ? "Mandando…" : "Receber código"}
                  </Button>
                  <p className="text-xs text-muted-foreground">Sem conta? Ela é criada no primeiro acesso.</p>
                </form>
              </CardContent>
            </>
          ) : (
            <>
              <CardHeader>
                <CardTitle className="text-xl">Digite o código</CardTitle>
                <CardDescription>
                  Mandamos um código de 6 dígitos para <span className="font-medium text-foreground">{email}</span>. Ele vale por 15 minutos.
                </CardDescription>
              </CardHeader>
              <CardContent className="flex flex-col gap-4">
                <InputOTP maxLength={6} value={code} autoFocus inputMode="numeric" pattern="^[0-9]*$"
                  aria-label="Código de 6 dígitos" disabled={verify.isPending}
                  onChange={(v) => { setCode(v); if (v.length === 6) check(v); }}>
                  <InputOTPGroup className="mx-auto">
                    {[0, 1, 2, 3, 4, 5].map((i) => <InputOTPSlot key={i} index={i} className="size-11 text-lg" />)}
                  </InputOTPGroup>
                </InputOTP>
                {verify.error && <p className="text-center text-sm text-destructive">{verify.error.message}</p>}
                <Button disabled={code.length !== 6 || verify.isPending} onClick={() => check(code)}>
                  {verify.isPending ? "Entrando…" : "Entrar"}
                </Button>
                <div className="flex items-center justify-between text-sm">
                  <Button variant="link" size="sm" className="px-0" onClick={() => setStep("email")}>
                    <ArrowLeft />
                    Outro e-mail
                  </Button>
                  <Button variant="link" size="sm" className="px-0" disabled={request.isPending} onClick={send}>
                    Mandar de novo
                  </Button>
                </div>
              </CardContent>
            </>
          )}
        </Card>
      </main>
    </div>
  );
}

// Para onde voltar depois de entrar: só caminhos do próprio site.
export function validateLoginSearch(raw: Record<string, unknown>): { volta?: string } {
  const v = raw.volta;
  return typeof v === "string" && v.startsWith("/") && !v.startsWith("//") ? { volta: v } : {};
}
