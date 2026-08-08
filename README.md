# Process Monitor com ações (Go) 📊

> Um `htop` mas **com ações** — ver processos em tempo real num TUI e **matar / re-priorizar (renice)** processos e jobs diretamente pela interface.

**Área:** ⚙️ Baixo nível / Sistemas · **Esforço:** 🟡 ~1-2 semanas · **Linguagem:** Go

---

## O que é

Um monitor de sistema de terminal que lista os processos (PID, utilizador, %CPU, %MEM, comando), atualiza em tempo real, e — o que o distingue de um `htop` só de leitura — deixa-te **interagir**: selecionar um processo e enviar-lhe um sinal (`SIGTERM`/`SIGKILL`) ou mudar-lhe a prioridade (`renice`). É a diferença entre "ver o sistema" e "controlar o sistema".

## O que juntas (conceitos)

- Ler dados de processos do SO (via `/proc` no Linux, ou API nativa no macOS)
- **TUI** com navegação, seleção e refresh em loop
- **Syscalls**: enviar sinais (`kill`), mudar prioridade (`setpriority`/`renice`)
- Ordenação e filtros (por CPU, memória, nome)
- Diálogos de confirmação para ações destrutivas

## Requisitos

| Requisito | Detalhe |
|---|---|
| **Go** | 1.22+ |
| **TUI** | [Bubble Tea](https://github.com/charmbracelet/bubbletea) (charmbracelet) ou [tview](https://github.com/rivo/tview) |
| **Dados de processos** | ⚠️ **Estás em macOS**, onde `/proc` **não existe**. Usa [`gopsutil`](https://github.com/shirou/gopsutil) (`shirou/gopsutil/v4/process`) — cross-platform, funciona em macOS e Linux. (Só se fores Linux-only é que vale ler `/proc` à mão.) |
| **Sinais / renice** | `os.Process.Signal()` / `syscall.Kill`, e `syscall.Setpriority` para o renice |
| **Nota macOS** | matar ou re-priorizar processos de outros utilizadores pode exigir `sudo`. Testa primeiro com processos teus. |

## Roadmap (milestones)

1. **Lista de processos** — via `gopsutil`: PID, user, CPU%, MEM%, comando.
2. **TUI em tabela** — renderizar a lista, scroll, seleção de linha.
3. **Refresh loop** — atualizar a cada ~1s sem piscar (Bubble Tea `tick`).
4. **Ordenar / filtrar** — por CPU, memória, nome; barra de pesquisa.
5. **Ação: kill** — tecla para `SIGTERM`, tecla para `SIGKILL`, com **diálogo de confirmação**.
6. **Ação: renice** — mudar prioridade do processo selecionado.
7. **(Bónus)** gráficos sparkline de CPU/memória globais no topo.

## Feito quando…

- Mostra processos em tempo real, ordenáveis e filtráveis.
- Consegues **matar** e **re-priorizar** um processo teu pela interface, com confirmação.
- README com GIF a matar um processo pela UI.

## Ângulo para o CV

"Escrevi um monitor de sistema interativo em Go que controla processos via syscalls." Mostra à-vontade com o SO (leitura de estado + sinais + prioridades) e com TUIs — e o "com ações" diferencia-te de mais um clone read-only de `htop`.
