// Tema claro ou escuro conforme o sistema. Os componentes leem a classe "dark" do <html>,
// e o mapa troca o mapa base junto.
export function followSystemTheme() {
  const dark = window.matchMedia("(prefers-color-scheme: dark)");
  const apply = () => document.documentElement.classList.toggle("dark", dark.matches);
  apply();
  dark.addEventListener("change", apply);
}
