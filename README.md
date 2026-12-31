# Fúria de Esparta

Jogo leve estilo *Vampire Survivors* em português, 100% offline e com **suporte a controle/joystick (Xbox, PlayStation e USB/Bluetooth)**, feito para rodar liso até em PCs modestos no Windows.

Agora na versão **v1.1.0**: **6 Deuses Jogáveis** (*Kratos, Zeus, Atena, Poseidon, Hades e Ares*), **10 armas + 10 evoluções míticas**, **escalonamento exponencial** dos inimigos, **enxames frenéticos** e **baús raros com 2 a 4 poderes**!

## Como baixar e jogar no Windows

Baixe diretamente pelos links abaixo (100% offline, zero instalação):

- **Download direto do executável Windows (64-bit):** [FuriaDeEsparta.exe](https://github.com/gilbertoeulalio30-m/furia-de-esparta/raw/main/FuriaDeEsparta.exe)
- **Download direto da versão portátil HTML5:** [furia_de_esparta.html](https://github.com/gilbertoeulalio30-m/furia-de-esparta/raw/main/furia_de_esparta.html)

1. **Executável nativo (`FuriaDeEsparta.exe`)** — Dê duplo clique em `FuriaDeEsparta.exe`. O jogo abre em janela própria dedicada (via Microsoft Edge ou Google Chrome em modo `--app`, ou no navegador padrão como fallback), sem janela preta de console, salva automaticamente seu progresso em `%APPDATA%\FuriaDeEsparta\save.json` e encerra sozinho ao fechar a janela.
   - *Observação:* como o executável não possui assinatura digital paga, o Windows SmartScreen pode exibir o aviso padrão. Clique em **Mais informações → Executar assim mesmo**.
2. **Arquivo único (`furia_de_esparta.html`)** — Dê duplo clique direto no arquivo `.html` para abrir instantaneamente em qualquer navegador (Edge, Chrome, Firefox, Opera). O progresso fica salvo no armazenamento local do navegador.

## 6 Personagens Jogáveis

| Herói | Título | Arma Inicial | Bônus & Fúria |
| --- | --- | --- | --- |
| **Kratos** | Fantasma de Esparta | *Lâminas do Caos* | HP 140 · Arm. 1 · `+15% Dano` (*Fúria Espartana*) |
| **Zeus** | Senhor do Trovão | *Raio de Zeus* | HP 120 · `-12% Recarga` (*Tempestade de Zeus* com raios extras) |
| **Atena** | Deusa da Sabedoria | *Arco de Atena* | HP 118 · Vel 230 · `+14% Crítico` (*Chuva Dourada*) |
| **Poseidon** | Senhor dos Mares | *Jato de Poseidon* | HP 138 · Arm. 2 · `+20% Área` (*Ira dos Mares* / maremoto) |
| **Hades** | Rei do Submundo | *Corvos de Hades* | HP 126 · `+0.8 Regen/s & +25% Coleta` (*Ceifa das Almas*) |
| **Ares** | Deus da Guerra | *Lança de Esparta* | HP 148 · Arm. 3 · `+18% Dano` (*Carnificina de Ares*) |

## Controles — Teclado e Mouse/Toque

| Ação | Tecla / Controle |
| --- | --- |
| Mover | `W` `A` `S` `D` ou Setas (ou clique/toque e arraste) |
| Esquiva Espartana (dash invencível) | `Shift` |
| Fúria Divina (quando barra chegar a 100%) | `Espaço`, `E` ou clique na barra |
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
| Fúria Divina | `Y`, `RB` ou `RT` | `△`, `R1` ou `R2` | Ativa a Fúria quando cheia (100%) |
| Rerrolar no Level-Up | `X` | `□` | Sorteia novas opções de bênção |
| Trocar herói (tela inicial) | `LB` / `RB` | `L1` / `R1` | Alterna entre os 6 deuses |
| Trocar fase (tela inicial) | `LT` / `RT` | `L2` / `R2` | Alterna entre as 3 fases |
| Iniciar / Pausar | `Start` | `Options` | Inicia jogo, pausa e retoma |

> Inclui **vibração leve (rumble)** na Esquiva, Fúria, dano recebido, Level-Up e Baú do Olimpo (nos controles compatíveis). Se quiser desempenho máximo em notebooks antigos, ative o **Modo Ultra-Leve** na tela inicial ou no menu de pausa.

## Progressão, Enxames e Balanceamento (v1.1.0)

- **Curva de XP mais longa e estratégica** (`Nv 1→2`: 95 XP; `Nv 5→6`: 510 XP; `Nv 10→11`: 1339 XP).
- **3 Fases com resistência e armadura crescentes**:
  - *Ruínas de Esparta* (Normal · Armadura 0 · `1.0× XP/◈`)
  - *Campos do Tártaro* (Difícil · HP `1.65×` · Armadura 4 · `1.35× XP/◈`)
  - *Monte Olimpo* (Lendário · HP `2.55×` · Armadura 10 · `1.75× XP/◈`)
- **Escalonamento exponencial (`Horda ×X.X`):** quanto mais forte e alto seu nível/build, mais resistentes, fortes e rápidos ficam os inimigos e chefes — e mais inimigos surgem ao mesmo tempo.
- **Enxames periódicos e por nível:** a cada ~60s e nos níveis 4, 8, 12, 16..., um anel veloz de até 52 inimigos cerca o jogador (`2.2×` taxa de spawn e badge `ENXAME!` no HUD).
- **Elites de Baú mais raros e recompensadores:** aparecem com muito menos frequência (após 65s, cooldown mínimo de 35s, máx. 1 ativo), mas concedem **2 a 3 poderes** no Baú do Olimpo (e **3 a 4 poderes** em Baús de Chefe!).

## 10 Armas e Evoluções Míticas

Combine uma Arma Nv 5 com sua Relíquia correspondente (ao abrir um Baú do Olimpo ou no Level-Up):

- **Lâminas do Caos** + *Brasa de Hefesto* → **Lâminas do Olimpo Infernal**
- **Turbilhão de Correntes** + *Botas de Hermes* → **Tempestade de Correntes**
- **Machado Gélido** + *Pedra da Sabedoria* → **Leviatã Perpétuo**
- **Arco de Atena** + *Pedra da Sabedoria* → **Flechas da Sabedoria**
- **Raio de Zeus** + *Orbe de Cronos* → **Ira do Olimpo**
- **Lança de Esparta** + *Brazão de Ares* → **Falange Eterna**
- **Chamas do Tártaro** + *Coração de Titã* → **Cataclismo do Tártaro**
- **Jato de Poseidon** + *Coração de Titã* → **Maremoto do Olimpo**
- **Escudo da Égide** + *Armadura Espartana* → **Égide de Atena**
- **Corvos de Hades** + *Ímã das Almas* → **Legião do Submundo**

## 5 Chefes cronometrados

Minotauro Rei (`02:00`), Medusa Gorgona (`04:00`), Ciclope Colosso (`06:00`), Cérbero Alfa (`08:00`) e Titã do Caos (`10:00`, com opção de **Modo Infinito** após a vitória).

## Compilar a partir do código-fonte

```bash
go test -v -race ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-H=windowsgui -s -w" -o FuriaDeEsparta.exe .
```
