# pmon — Process Monitor com ações (Go) 📊

> Um `htop` mas **com ações** — ver processos em tempo real num TUI e **matar / re-priorizar (renice)** processos diretamente pela interface.

**Área:** ⚙️ Baixo nível / Sistemas · **Linguagem:** Go · **Plataformas:** macOS e Linux

---

```
CPU  14.0%       ▁▁▁▁  MEM  69.1%       ▅▅▅▅ (16.6 GiB / 24.0 GiB)
      PID USER        CPU% ↓    MEM% COMMAND
>   64866 afonsopm      27.8     3.2 /Applications/Zen.app/Contents/MacOS/plugin-container.app/...
      573 afonsopm      24.5     1.4 /Applications/Zen.app/Contents/MacOS/gpu-helper.app/...
      505 afonsopm      24.4     0.6 /Applications/iTerm.app/Contents/MacOS/iTerm2
    53703 afonsopm      11.1     2.6 python
      485 afonsopm      11.1     3.7 /Applications/Zen.app/Contents/MacOS/zen
     1079 afonsopm       4.5     0.7 .../XPCServices/VTDecoderXPCService.xpc/.../VTDecoderXPCService
401 processos
↑ ↓/j navegar  •  k SIGTERM K SIGKILL r renice  •  c/m/p/n/u ordenar  •  / pesquisar  •  q sair
```

## Correr

```sh
go run ./cmd/pmon
```

Ou compilar:

```sh
go build -o pmon ./cmd/pmon && ./pmon
```

Requer Go 1.22+. Não precisa de privilégios para *ver* processos. Para agir sobre
processos de outros utilizadores pode ser preciso `sudo` — a aplicação diz-to
quando o sistema recusa.

## Teclas

| Tecla | Ação |
|---|---|
| `↑` / `↓` `j` | Navegar |
| `pgup` `pgdn` `home` `end` | Saltar |
| `c` `m` `p` `n` `u` | Ordenar por CPU, memória, PID, nome, utilizador |
| repetir a mesma tecla | Inverter o sentido da ordenação |
| `/` | Pesquisar (filtra nome, comando e utilizador) |
| `k` | **SIGTERM** ao processo selecionado |
| `K` | **SIGKILL** ao processo selecionado |
| `r` | **Renice** — mudar a prioridade |
| `q` `ctrl+c` | Sair |

Nenhuma ação destrutiva acontece sem um diálogo de confirmação. `k` está
reservado ao SIGTERM, por isso subir na lista faz-se com `↑`.

## O que faz

- Lista processos em tempo real com refresh de 1 segundo — PID, utilizador, %CPU, %MEM e comando.
- Ordena por qualquer coluna, nos dois sentidos, com o resultado imediato.
- Filtra por texto em tempo real, sem parar o refresh.
- **Mata** processos com SIGTERM ou SIGKILL, e **re-prioriza** com renice, sempre com confirmação.
- Mostra CPU e memória globais no topo, com sparklines do histórico recente.

O `%CPU` é calculado por **delta** entre snapshots consecutivas, não é a média
acumulada desde o arranque do processo — é por isso que os valores correspondem
ao que está mesmo a consumir agora. A primeira snapshot mostra zeros, porque
ainda não há intervalo com que comparar.

## Arquitetura

```
cmd/pmon            arranque do programa Bubble Tea
internal/proc       recolha do estado do SO via gopsutil; %CPU por delta
internal/actions    sinais e prioridades via syscalls, atrás de uma interface
internal/view       ordenação e filtragem — funções puras, sem I/O
internal/ui         o model Bubble Tea: tabela, modos, diálogos
internal/sparkline  buffer circular e render em blocos ▁▂▃▄▅▆▇█
```

Duas decisões que moldaram o resto:

**A seleção segue o PID, não a linha.** Com a lista a reordenar a cada segundo, seguir
o índice faria a seleção saltar para outro processo. Segue o PID — mas só depois de
mexeres o cursor, senão o arranque prendia-se ao processo que por acaso ordenasse
primeiro na snapshot inicial (em que todos têm CPU zero) e arrastava a vista para
longe do topo.

**O PID alvo é fixado quando o diálogo abre.** Se a lista reordenar entre carregares
em `k` e confirmares, o sinal vai à mesma para o processo que escolheste. É a
diferença entre matar o que querias e matar o que passou a estar naquela linha.

**No macOS**, `PPID`, utilizador, nice e estado vêm de uma única chamada em lote ao
`ps`, em vez de um subprocesso por PID. Uma recolha de 400 processos leva ~35 ms,
com folga larga para o refresh de 1 s.

## Testes

```sh
go test ./...
```

Nenhum teste envia sinais reais nem altera prioridades de processos reais: as
syscalls estão atrás de uma interface e os testes correm contra um fake.

## GIF da demo

Ainda por gravar. Com [`vhs`](https://github.com/charmbracelet/vhs) instalado:

```sh
brew install vhs
vhs demo.tape
```

O ficheiro `demo.tape` já está no repositório e produz `demo.gif`.
