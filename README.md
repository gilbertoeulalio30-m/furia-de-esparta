# Fúria de Esparta

Jogo leve estilo *Vampire Survivors* em português, 100% offline, disponível para **Windows (`.exe`)**, **Android (`.apk`)** e **Navegador (`.html`)**, com **suporte a controle/joystick (Xbox, PlayStation e USB/Bluetooth)** e **controles táteis ergonômicos**.

Agora na versão **v1.3.0**: port nativo para **Android** (`~230 KB`!) com **analógico flutuante suave**, **botões dedicados de Esquiva e Fúria com anel de recarga**, **multi-touch real**, **vibração tátil** e **interface compacta em paisagem**!

## Como baixar e jogar

Baixe diretamente pelos links abaixo (100% offline):

- **Android (`.apk`, Android 7.0+):** [FuriaDeEsparta.apk](https://github.com/gilbertoeulalio30-m/furia-de-esparta/raw/main/FuriaDeEsparta.apk)
- **Windows (`.exe`, 64-bit):** [FuriaDeEsparta.exe](https://github.com/gilbertoeulalio30-m/furia-de-esparta/raw/main/FuriaDeEsparta.exe)
- **Portátil HTML5 (qualquer navegador):** [furia_de_esparta.html](https://github.com/gilbertoeulalio30-m/furia-de-esparta/raw/main/furia_de_esparta.html)

### No Android (`FuriaDeEsparta.apk`)
1. Baixe o arquivo `FuriaDeEsparta.apk` no celular e toque para instalar.
2. Caso o Android peça permissão por ser um APK direto fora da Play Store, ative **Instalar apps desconhecidos / Fontes desconhecidas** para o navegador ou gerenciador de arquivos e conclua a instalação.
3. O jogo abre em tela cheia horizontal (paisagem), respeita o recorte da câmera (*notch*), mantém a tela ligada durante as partidas, salva automaticamente seu progresso no aparelho e pausa sozinho se você trocar de app.

### No Windows (`FuriaDeEsparta.exe`)
1. Dê duplo clique em `FuriaDeEsparta.exe`. O jogo abre em janela própria dedicada (via Microsoft Edge ou Google Chrome em modo `--app`, ou no navegador padrão como fallback), sem janela preta de console, salva automaticamente seu progresso em `%APPDATA%\FuriaDeEsparta\save.json` e encerra sozinho ao fechar a janela.
   - *Observação:* como o executável não possui assinatura digital paga, o Windows SmartScreen pode exibir o aviso padrão. Clique em **Mais informações → Executar assim mesmo**.
2. Ou dê duplo clique direto no arquivo `furia_de_esparta.html` para abrir instantaneamente em qualquer navegador (Edge, Chrome, Firefox, Opera).

## Novidades da v1.3.0 (Port Android)

- **APK nativo ultraleve (`~230 KB`):** WebView 100% offline com modo imersivo, `sensorLandscape`, suporte a *notch* (`shortEdges`), `SharedPreferences` para backup do progresso e botão Voltar nativo (pausa/fecha modais; duplo toque no menu sai).
- **Analógico virtual flutuante prazeroso de usar:** surge exatamente onde o polegar esquerdo toca, acompanha o dedo com suavidade (*soft-follow*), tem curva responsiva com zona morta calibrada e opção de alternar para **Analógico: Fixo** no menu ou na pausa.
- **Multi-touch de resposta imediata:** botões circulares de **Esquiva** (com anel dourado/ígneo de *Asas de Ícaro*) e **Fúria** (com anel na cor do herói e pulso ao encher) acionam instantaneamente no `pointerdown` sem atrapalhar o movimento do polegar esquerdo.
- **Vibração tátil (`Haptics`):** feedback sutil na esquiva, fúria pronta, ativação da fúria, dano recebido, subida de nível, chefes e enxames (pode ser desligado em **Vibração: ON/OFF**).
- **HUD e telas otimizadas para celular na horizontal:** barras e botões fora da zona dos polegares, câmera com zoom responsivo para enxergar bem a arena e cartas de Level-Up lado a lado sem precisar rolar.

## Novidades da v1.2.0

- **Limite de velocidade perto do jogador:** inimigos comuns e Elites dourados nunca mais correm mais rápido que você quando estão próximos (`dist <= 280px` ficam limitados a `84–86%` da sua velocidade de caminhada), permitindo sempre esquivar e reposicionar.
- **Mais vida espalhada pelo mapa inteiro:** cálices de vida (`+38 HP`) com brilho carmesim surgem continuamente à sua volta em distância equilibrada (mínimo `300px` entre si), e ânforas/braseiros se reciclam conforme você explora.
- **Nova Relíquia — *Asas de Ícaro*:** `-18%` tempo de recarga da Esquiva, `+12%` alcance e explosão ígnea ao esquivar por nível! (Agora são **9 Relíquias**.)
- **Dificuldades Difícil e Lendário suavizadas:**
  - *Ruínas de Esparta* (Normal): HP `1.0×`, Dano `1.0×`, Armadura `0`, `1.0× XP/◈`
  - *Campos do Tártaro* (Difícil): HP `1.32×`, Dano `1.14×`, Vel `1.06×`, Armadura `2`, `1.35× XP/◈`
  - *Monte Olimpo* (Lendário): HP `1.78×`, Dano `1.30×`, Vel `1.12×`, Armadura `5`, `1.75× XP/◈`
- **Visuais exclusivos estilo God of War para os 5 Chefes**, com nameplate acima do chefe, ícones próprios no Grimório e seta vermelha-dourada na borda da tela quando fora de visão:
  - **Minotauro Rei** (`02:00`): armadura com fornalha no peito, argola dourada, chifres com anéis de ferro e machado duplo em chamas.
  - **Medusa Gorgona** (`04:00`): cauda serpentina ondulante, 6 serpentes animadas no cabelo e olhos verde-neon petrificantes.
  - **Ciclope Colosso** (`06:00`): ombreira de espinhos, cicatriz, único olho gigante central e clava de pedra com espinhos.
  - **Cérbero Alfa** (`08:00`): juba de fogo, correntes quebradas e 3 cabeças caninas rosnando.
  - **Titã do Caos** (`10:00`, Chefe Final): corpo de obsidiana com fissuras de lava, coroa vulcânica, correntes douradas e rochas em chamas orbitando.

## 6 Personagens Jogáveis

| Herói | Título | Arma Inicial | Bônus & Fúria |
| --- | --- | --- | --- |
| **Kratos** | Fantasma de Esparta | *Lâminas do Caos* | HP 140 · Arm. 1 · `+15% Dano` (*Fúria Espartana*) |
| **Zeus** | Senhor do Trovão | *Raio de Zeus* | HP 120 · `-12% Recarga` (*Tempestade de Zeus* com raios extras) |
| **Atena** | Deusa da Sabedoria | *Arco de Atena* | HP 118 · Vel 230 · `+14% Crítico` (*Chuva Dourada*) |
| **Poseidon** | Senhor dos Mares | *Jato de Poseidon* | HP 138 · Arm. 2 · `+20% Área` (*Ira dos Mares* / maremoto) |
| **Hades** | Rei do Submundo | *Corvos de Hades* | HP 126 · `+0.8 Regen/s & +25% Coleta` (*Ceifa das Almas*) |
| **Ares** | Deus da Guerra | *Lança de Esparta* | HP 148 · Arm. 3 · `+18% Dano` (*Carnificina de Ares*) |

## Controles — Teclado, Mouse/Toque e Joystick

| Ação | Teclado | Xbox / PlayStation |
| --- | --- | --- |
| Mover / Navegar | `WASD` / Setas | Analógico Esq. / D-Pad |
| Confirmar | Clique / `1` `2` `3` | `A` / `✕` |
| Esquiva / Voltar | `Shift` | `B` ou `LB` (`○` ou `L1`) |
| Fúria Divina | `Espaço` / `E` | `Y`, `RB` ou `RT` (`△`, `R1` ou `R2`) |
| Rerrolar (Level-Up) | `R` | `X` / `□` |
| Herói / Fase (início) | Clique | `LB`/`RB` · `LT`/`RT` |
| Iniciar / Pausar | `Esc` / `P` | `Start` / `Options` |

## 10 Armas e Evoluções Míticas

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

## Compilar a partir do código-fonte

```bash
# Windows (.exe)
go test -v -race ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-H=windowsgui -s -w" -o FuriaDeEsparta.exe .

# Android (.apk — requer JDK 11+ e Android SDK 35 em $ANDROID_HOME)
python3 android/generate_icons.py
bash android/build_apk.sh
```
