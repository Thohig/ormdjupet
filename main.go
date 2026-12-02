//go:build !js

package main

// Ormdjupet med den lokala servern: för att prova och utveckla på spelledarens
// dator, utan skalet. Den andra öppnar, på samma wifi, en av adresserna som
// skrivs ut, och värdsidan ligger på /vardsida.html.

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"slices"
	"strings"

	"djupet/grund"
)

func main() {
	addr := flag.String("addr", "0.0.0.0:8080", "adress och port att lyssna på")
	mapp := flag.String("data", "data", "mapp med datafilerna (de inbyggda används när en fil saknas)")
	klient := flag.String("klient", "klient/dist", "mapp med den byggda klienten")
	fro := flag.Uint64("fro", 0, "frö för första vandringen; samma frö och samma önskemål ger samma vandring (0 = slumpat)")
	avtryckFil := flag.String("avtryck", "", "med -simulera och -ai 2: spela bara mötesläget -mote och skriv avtrycket av varje takt i filen, för verktyg/froprov.mjs")
	nattFlagga := flag.Float64("natt", -1, "nattens längd i minuter, som 2 för att prova dånet och gryningen (0 för ingen gräns); gäller också -simulera")
	minst := flag.Int("min", 2, "så många som behövs för att båda ska vara redo, AI-kamraten inräknad (1 för att prova ensam)")
	ai := flag.Int("ai", 0, "så många AI-vandrare den här gången: 0, 1, eller 2 för två AI-vandrare (och med -simulera, vandringar); annars gäller Sällskap på värdsidan")
	sprak := flag.String("sprak", standard.Sprak, "språket: sv eller en")
	instFil := flag.String("installningar", grund.Installningsfil("Ormdjupet"), "fil där spelledarens inställningar sparas (tom för att inte spara)")
	kontrollera := flag.Bool("kontrollera", false, "kontrollera datafilerna och avsluta")
	oppna := flag.Bool("oppna", false, "öppna värdsidan i webbläsaren när servern har startat")
	karta := flag.String("karta", "", "rita djupet runt ingångarna för fröet (-fro) som en PNG i filen och avsluta")
	provmote := flag.String("provmote", "", "provet av mötet (verktyg/motesprov.mjs): ställ den andra vandraren bredvid den första (mote), nära bakom en mur (nara) eller död nära bakom en mur (viskning) när ni går ner; bara lokalt")
	sim := flag.Int("simulera", 0, "bygg djupet för så många frön från -fro och skriv hur det blev")
	mote := flag.String("mote", "ibland", "mötesläget för -karta och -simulera: sallan, ibland eller ofta")
	rader := flag.Int("rader", 6, "chunkrader åt varje håll från ingångarna för -karta och -simulera")
	personlighet := flag.String("personlighet", "", "AI-vandrarnas personligheter för -simulera -ai 2, som forsiktig,girig (tom för slumpen)")
	flag.Parse()

	// De sparade inställningarna gäller, utom det som anges med flaggor:
	// det gäller bara den här gången.
	inst := standard
	if err := grund.LasJSONFil(*instFil, &inst); err != nil {
		fmt.Printf("Kunde inte läsa de sparade inställningarna (%v). Använder standard.\n", err)
		inst = standard
	}
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "ai":
			inst.Sallskap = sallskapMedAI(*ai)
		case "sprak":
			inst.Sprak = *sprak
		}
	})
	inst = inst.normalisera()

	d, kalla, err := lasData(*mapp, inst.Sprak)
	if err != nil {
		log.Fatalf("datafilerna: %v", err)
	}
	if *kontrollera {
		fmt.Println("Datafilerna är i ordning:", kalla)
		for _, s := range sprakkoder[1:] {
			if _, _, err := lasData(*mapp, s); err != nil {
				log.Fatalf("översättningen till %s: %v", s, err)
			}
			status, err := oversattningsstatus(*mapp, s)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Print(status)
		}
		return
	}

	if *karta != "" || *sim > 0 {
		if !slices.Contains(moteslagen, *mote) {
			log.Fatalf("mötesläget ska vara ett av %v", moteslagen)
		}
		f := *fro
		if f == 0 {
			f = grund.SlumpatFro()
		}
		if *sim > 0 {
			aiAngiven := false
			flag.Visit(func(fl *flag.Flag) { aiAngiven = aiAngiven || fl.Name == "ai" })
			if aiAngiven && *ai == 2 {
				var pers []string
				if *personlighet != "" {
					pers = strings.Split(*personlighet, ",")
				}
				var avtr io.Writer
				if *avtryckFil != "" {
					fil, err := os.Create(*avtryckFil)
					if err != nil {
						log.Fatal(err)
					}
					defer fil.Close()
					avtr = fil
				}
				if err := simuleraVandringar(d, *sim, f, pers, max(0, *nattFlagga), avtr, *mote, os.Stdout); err != nil {
					log.Fatalf("simuleringen: %v", err)
				}
				return
			}
			simuleraDjupet(&d.Djupet, &d.Platser, &d.Rummen, *mote, *sim, f, *rader, os.Stdout)
			return
		}
		fil, err := os.Create(*karta)
		if err != nil {
			log.Fatal(err)
		}
		dj := nyttDjup(f, &d.Djupet, *mote)
		dj.platser = &d.Platser
		dj.rummen = &d.Rummen
		dj.handelser = &d.Handelser
		dj.tva = &d.Tva
		if err := ritaKarta(dj, fil, *rader, 3, golvfarger(&d.Kartan)); err != nil {
			log.Fatal(err)
		}
		fil.Close()
		fmt.Printf("Djupet för fröet %d (%s) är ritat i %s.\n", f, *mote, *karta)
		return
	}

	l := nyLobby(d, *minst)
	l.mote, l.personlighet = inst.Mote, inst.Personlighet
	l.natt = d.nattMinuter(inst.Natt)
	if *nattFlagga >= 0 {
		l.natt, l.nattLast = *nattFlagga, true
	}
	l.provmote = *provmote
	k := grund.NyKvall(l, l.regler(inst.Franvaro), *fro)
	k.Gor(func() { l.sattSallskap(k, inst) })

	srv := grund.NyServer(k, *klient)
	_, port, _ := net.SplitHostPort(*addr)
	adresser := func() []string {
		var ut []string
		for _, ip := range grund.LanAdresser() {
			ut = append(ut, "http://"+ip+":"+port+"/")
		}
		return append(ut, "http://localhost:"+port+"/")
	}
	v := &vard{
		k: k, l: l, mapp: *mapp, inst: inst,
		spara:    func(s Installningar) error { return grund.SparaJSONFil(*instFil, s) },
		adresser: adresser,
		stang:    srv.Stang,
	}
	v.rutter(srv.Mux)

	fmt.Println("Ormdjupet är öppet.")
	fmt.Println("Texter från:", kalla)
	fmt.Println()
	fmt.Println("Den andra öppnar, på samma wifi:")
	for _, a := range adresser() {
		fmt.Println(" ", a)
	}
	fmt.Println()
	fmt.Println("Värdsidan (bara på den här datorn):")
	fmt.Printf("  http://localhost:%s/vardsida.html\n", port)
	fmt.Println()
	fmt.Println("Stäng kvällen med Ctrl+C eller knappen på värdsidan.")
	if *oppna {
		if err := exec.Command("open", "http://localhost:"+port+"/vardsida.html").Start(); err != nil {
			fmt.Println("Kunde inte öppna webbläsaren.")
		}
	}
	if err := srv.Lyssna(*addr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
