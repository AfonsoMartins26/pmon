# Grava a demo do pmon.  Requer https://github.com/charmbracelet/vhs
#
#   vhs demo.tape   ->  demo.gif
#
# A demo mata um processo de teste próprio, para não mexer em nada do sistema:
# arranca um `sleep`, procura-o pelo nome, e mata-o pela interface.

Output demo.gif

Set Shell zsh
Set FontSize 15
Set Width 1200
Set Height 640
Set Padding 20
Set Theme "Catppuccin Mocha"

# Um processo descartável para a demo poder matar sem consequências.
Hide
Type "go build -o /tmp/pmon ./cmd/pmon && sleep 9999 &" Enter
Sleep 3s
Type "clear" Enter
Show

Type "/tmp/pmon" Enter
Sleep 4s

# A lista ordenada por CPU, a atualizar.
Sleep 2s

# Ordenar por memória, e inverter.
Type "m"
Sleep 2s
Type "m"
Sleep 2s

# Voltar a CPU.
Type "c"
Sleep 2s

# Procurar o processo de teste.
Type "/"
Sleep 500ms
Type "sleep"
Sleep 2500ms
Enter
Sleep 1s

# Matar com SIGTERM, com o diálogo de confirmação à vista.
Type "k"
Sleep 2500ms
Enter
Sleep 2500ms

# Limpar o filtro e voltar à lista completa.
Type "/"
Escape
Sleep 2s

Type "q"
Sleep 1s
