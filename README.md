# ddw

Um wrapper simples para o comando `dd`, escrito em Go, para facilitar a gravação de imagens ISO em pendrives.

## Funcionalidades

- Interface mais simples que o `dd`.
- Exibe o progresso da gravação.
- Mostra o tempo total da operação.
- Utiliza `bs=4M` e `oflag=sync` por padrão.

## Requisitos

- Linux
- Go 1.24+
- `dd` instalado
- Permissão de administrador (`sudo` ou `doas`)

## Compilação

```bash
git clone https://github.com/Lucasjkofcc/ddw.git
cd ddw
go build
```

Ou:

```bash
go install
```

## Uso

```bash
sudo ddw -iso <arquivo.iso> -pen </dev/sdX>
```

### Exemplo

```bash
sudo ddw -iso archlinux-2026.07.01-x86_64.iso -pen /dev/sdb
```

## Ajuda

```bash
ddw -h
```

Saída:

```text
Usage of ddw:
  -iso string
        Arquivo Iso
  -pen string
        Pendrive (se não souber use lsblk para listar os dispositivos)
```

## Como descobrir o pendrive

Antes de gravar uma ISO, liste os dispositivos:

```bash
lsblk
```

Exemplo:

```text
NAME   SIZE TYPE
sda   465G disk
sdb    29G disk
```

Neste caso, o pendrive é `/dev/sdb`.

> Nunca utilize uma partição (`/dev/sdb1`). Informe o disco inteiro (`/dev/sdb`).

## Aviso

O `dd` sobrescreve completamente o dispositivo informado.

Verifique cuidadosamente o destino antes de executar o comando.

## Licença

MIT