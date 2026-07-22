package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func main() {
	iso := flag.String("iso", "", "Arquivo Iso")
	pendrive := flag.String("pen", "", "Pendrive (se não souber use lsblk para listar os dispositivos)")
	flag.Parse()

	if *iso == "" {
		fmt.Println("Uso: -iso <iso> -pen </dev/pendrive>")
	}
	if *pendrive == "" {
		fmt.Println("Uso: -iso <iso> -pen </dev/pendrive>")
	}
	tempo_inicio := time.Now()
	cmd := exec.Command("dd", "if="+*iso, "of="+*pendrive, "bs=4M", "status=progress", "oflag=sync")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	err := cmd.Run()
	tempo_final := time.Now()
	tempo_demorado := tempo_final.Sub(tempo_inicio)
	if err != nil {
		fmt.Println("Erro ao usar o dd (dica tente usar o sudo!)")
		os.Exit(1)
	}
	fmt.Println("Iso Gravado Com Sucesso :)")
	fmt.Println("Tempo Demorado:", tempo_demorado)
}
