# Fúria de Esparta

Jogo leve estilo *Vampire Survivors* em português, 100% offline e com **suporte a controle/joystick (Xbox, PlayStation e USB/Bluetooth)**, feito para rodar liso até em PCs modestos no Windows. Protagonista espartano careca inspirado no Kratos, com tatuagem vermelha, barba e **Lâminas do Caos** presas por correntes articuladas em chamas.

## Como baixar e jogar no Windows

Baixe diretamente pelos links abaixo (100% offline, zero instalação):

- **Download direto do executável Windows (64-bit):** [FuriaDeEsparta.exe](https://github.com/gilbertoeulalio30-m/furia-de-esparta/raw/main/FuriaDeEsparta.exe)
- **Download direto da versão portátil HTML5:** [furia_de_esparta.html](https://github.com/gilbertoeulalio30-m/furia-de-esparta/raw/main/furia_de_esparta.html)

1. **Executável nativo (`FuriaDeEsparta.exe`)** — Dê duplo clique em `FuriaDeEsparta.exe`. O jogo abre em janela própria dedicada (via Microsoft Edge ou Google Chrome em modo `--app`, ou no navegador padrão como fallback), sem janela preta de console, salva automaticamente seu progresso em `%APPDATA%\FuriaDeEsparta\save.json` e encerra sozinho ao fechar a janela.
   - *Observação:* como o executável não possui assinatura digital paga, o Windows SmartScreen pode exibir o aviso padrão. Clique em **Mais informações → Executar assim mesmo**.
2. **Arquivo único (`furia_de_esparta.html`)** — Dê duplo clique direto no arquivo `.html` para abrir instantaneamente em qualquer navegador (Edge, Chrome, Firefox, Opera). O progresso fica salvo no armazenamento local do navegador.

## Controles — Teclado e Mouse/Toque

| Ação | Tecla / Controle |
| --- | --- |
| Mover | `W` `A` `S` `D` ou Setas (ou clique/toque e arraste) |
| Esquiva Espartana (dash invencível) | `Shift` |
| Fúria Espartana (quando barra chegar a 100%) | `Espaço`, `E` ou clique na barra |
| Escolher bênção no Level-Up | `1`, `2`, `3` (ou clique no card) |
| Rerrolar escolhas no Level-Up | `R` ou botão **Rerrolar** |
| Pausar / ver build e opções | `Esc` ou `P` |

## Controles — Joystick / Gamepad (Xbox, PlayStation e USB)

Conecte o controle e aperte qualquer botão: o indicador **Controle: Conectado** acende no canto superior direito da tela inicial.

| Ação | Xbox | PlayStation | Função |
| --- | --- | --- | --- |
| Mover / Navegar menus | Analógico Esq. / D-Pad | Analógico Esq. / D-Pad | Move o herói e seleciona opções |
| Confirmar | `A` | `✕` | Seleciona botão ou card no Level-Up |
| Esquiva / Voltar | `B` ou `LB` | `○` ou `L1` | Esquiva em combate; volta/fecha nos menus |
| Fúria Espartana | `Y`, `RB` ou `RT` | `△`, `R1` ou `R2` | Ativa a Fúria quando cheia (100%) |
| Rerrolar no Level-Up | `X` | `□` | Sorteia novas opções de bênção |
| Trocar fase / abas | `LB` / `RB` | `L1` / `R1` | Alterna fases (início), abas (Grimório) e cards |
| Iniciar / Pausar | `Start` | `Options` | Inicia jogo, pausa e retoma |

> Inclui **vibração leve (rumble)** na Esquiva, Fúria, dano recebido, Level-Up e Baú do Olimpo (nos controles compatíveis). Se quiser desempenho máximo em notebooks antigos, ative o **Modo Ultra-Leve** na tela inicial ou no menu de pausa.

## Conteúdo

- **3 Fases**: *Ruínas de Esparta* (Normal, `1.0×`), *Campos do Tártaro* (Difícil, `1.3× XP/Dracmas`) e *Monte Olimpo* (Lendário, `1.6× XP/Dracmas`).
- **Altar de Esparta (upgrades permanentes)**: Força de Ares, Vitalidade de Titã, Passos de Hermes, Tributo Dourado, Dado do Oráculo (rerrolagens) e Ressurreição Espartana.
- **8 Armas + Evoluções Míticas** (Nv 5 + Relíquia correspondente, liberada no Baú do Olimpo ou no Level-Up):
  - **Lâminas do Caos** + *Brasa de Hefesto* → **Lâminas do Olimpo Infernal**
  - **Turbilhão de Correntes** + *Botas de Hermes* → **Tempestade de Correntes**
  - **Machado Gélido** + *Pedra da Sabedoria* → **Leviatã Perpétuo**
  - **Raio de Zeus** + *Orbe de Cronos* → **Ira do Olimpo**
  - **Lança de Esparta** + *Brazão de Ares* → **Falange Eterna**
  - **Chamas do Tártaro** + *Coração de Titã* → **Cataclismo do Tártaro**
  - **Escudo da Égide** + *Armadura Espartana* → **Égide de Atena**
  - **Corvos de Hades** + *Ímã das Almas* → **Legião do Submundo**
- **5 Chefes cronometrados**: Minotauro Rei (`02:00`), Medusa Gorgona (`04:00`), Ciclope Colosso (`06:00`), Cérbero Alfa (`08:00`) e Titã do Caos (`10:00`, com opção de **Modo Infinito** após a vitória).
- **Ânforas e Braseiros quebráveis**: Banquete (+HP), Ímã Divino, Orbe de Fúria, Raio Purificador e Dracmas.
- **Áudio procedural (Web Audio API)**: chicotes de corrente, trovão, gelo, escala de coleta de gemas, trompa de level-up e alarme de chefe (com botão de mudo).

## Compilar a partir do código-fonte

```bash
go test -v ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-H=windowsgui -s -w" -o FuriaDeEsparta.exe .
```
