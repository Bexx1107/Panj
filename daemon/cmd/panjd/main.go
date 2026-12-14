// Command panjd runs the Panj Go Daemon server for the Panj Web UI and Coding Harness.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"panj-daemon/internal/agent"
	"panj-daemon/internal/api"
	"panj-daemon/internal/config"
	"panj-daemon/internal/skills"
	"panj-daemon/internal/updater"
)

func main() {
	portFlag := flag.Int("port", 9758, "Vrata strežnika HTTP (privzeto: 9758)")
	hostFlag := flag.String("host", "127.0.0.1", "Naslov strežnika HTTP (privzeto: 127.0.0.1)")
	parentExeFlag := flag.String("parent-exe", "", "Pot do nadrejenega namiznega programa (Panj.exe)")
	flag.Parse()

	if *parentExeFlag != "" {
		updater.SetParentExecutable(*parentExeFlag)
	}

	// 1. Naloži nastavitve in združi shranjene ključe ter okoljske spremenljivke
	settings := config.LoadConfig()

	// 2. Zagotovi privzete veščine v ~/.panj/skills
	if err := skills.EnsureBuiltinSkillsSeeded(); err != nil {
		log.Printf("Opozorilo: inicializacija veščin ni uspela: %v", err)
	}

	// 3. Inicializiraj upravitelja agenta
	hm := agent.NewHarnessManager(settings)

	// 4. Ustvari strežnik API
	server := api.NewServer(*portFlag, *hostFlag, settings, hm)

	// 5. Izpiši zagonsko obvestilo
	fmt.Printf("Panj strežnik (panjd) posluša na http://%s:%d/app/\n", *hostFlag, *portFlag)
	if *hostFlag == "0.0.0.0" {
		netInfo := config.GetNetworkInfo(settings, *portFlag)
		if lanIP, ok := netInfo["lan_ip"].(string); ok && lanIP != "127.0.0.1" && lanIP != "" {
			fmt.Printf("Panj v lokalnem omrežju na http://%s:%d/app/\n", lanIP, *portFlag)
		}
	}

	// 6. Obdelaj sistemske signale za varno zaustavitev
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Strežnik Panj se ni mogel zagnati: %v", err)
		}
	}()

	<-stop
	fmt.Println("\nZaustavljam strežnik Panj ...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Napaka med zaustavljanjem strežnika: %v", err)
	}
	fmt.Println("Strežnik Panj je zaustavljen.")
}
