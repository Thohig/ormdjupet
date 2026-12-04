//go:build !js

package main

// Ormdjupet med den lokala servern: för att prova och utveckla på spelledarens
// dator, utan skalet. Den andra öppnar, på samma wifi, en av adresserna som
// skrivs ut, och värdsidan ligger på /vardsida.html.

import (
	"flag"
	"fmt"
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
	nattFlagga := flag.Float64("natt", -1, "nattens längd i minuter, som 2 för att prova dånet och gryningen (0 för ingen gräns); gäller också -simulera")
	instFil := flag.String("installningar", grund.Installningsfil("Ormdjupet"), "fil där inställningarna sparas (tom för att inte spara)")
	kontrollera := flag.Bool("kontrollera", false, "kontrollera datafilerna och avsluta")
	oppna := flag.Bool("oppna", false, "öppna spelet i webbläsaren när servern har startat")
	karta := flag.String("karta", "", "rita djupet runt ingångarna för fröet (-fro) som en PNG i filen och avsluta")
	strid := flag.Int("strid", 0, "låt varje klass möta varje varelse så många gånger och skriv hur det gick, och avsluta")
	ge := flag.String("ge", "", "föremål vandraren har i säcken från början, med komma emellan (som krok,dyrkar), för att pröva dem; sparas inte bland de bästa")
	niva := flag.Int("niva", 1, "nivån vandringen börjar på, för att pröva djupet (1 överst); sparas inte bland de bästa")
	hjartat := flag.Bool("hjartat", false, "med -provspel: börja på den nedersta nivån och gå direkt till kistan i hjärtat, för att mäta vägen hem")
	vander := flag.Int("vander", 0, "med -provspel: vänd hem när guldet är värt så mycket uppe, eller på botten, och låt kistan i hjärtat vara")
	provspel := flag.Int("provspel", 0, "låt provspelaren spela så många nätter från -fro, med -natt och -niva, och skriv hur det gick, och avsluta")
	sim := flag.Int("simulera", 0, "bygg djupet för så många frön från -fro och skriv hur det blev")
	mote := flag.String("mote", "ibland", "mötesläget för -karta och -simulera: sallan, ibland eller ofta")
	rader := flag.Int("rader", 6, "chunkrader åt varje håll från ingångarna för -karta och -simulera")
	flag.Parse()

	// De sparade inställningarna gäller, utom det som anges med flaggor:
	// det gäller bara den här gången.
	inst := standard
	if err := grund.LasJSONFil(*instFil, &inst); err != nil {
		fmt.Printf("Kunde inte läsa de sparade inställningarna (%v). Använder standard.\n", err)
		inst = standard
	}
	inst = inst.normalisera()

	d, kalla, err := lasData(*mapp, inst.Sprak)
	if err != nil {
		log.Fatalf("datafilerna: %v", err)
	}
	if *kontrollera {
		fmt.Println("Datafilerna är i ordning:", kalla)
		return
	}

	if *strid > 0 {
		simuleraStrid(d, *strid, max(1, *fro), os.Stdout)
		return
	}
	if *provspel > 0 {
		f := max(1, *fro)
		minuter := float64(d.Natten.Forval)
		if *nattFlagga >= 0 {
			minuter = *nattFlagga
		}
		provspela(d, *provspel, f, *niva, minuter, *hjartat, *vander, os.Stdout)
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
			simuleraDjupet(&d.Djupet, &d.Platser, &d.Rummen, *mote, *sim, f, *rader, os.Stdout)
			simuleraNivaer(d, *sim, f, os.Stdout)
			simuleraRamarna(d, *sim, f, os.Stdout)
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
		if err := ritaKarta(dj, fil, *rader, 3, golvfarger(&d.Kartan)); err != nil {
			log.Fatal(err)
		}
		fil.Close()
		fmt.Printf("Djupet för fröet %d (%s) är ritat i %s.\n", f, *mote, *karta)
		return
	}

	l := nyLobby(d, 1)
	l.natt = d.nattMinuter(inst.Natt)
	if *nattFlagga >= 0 {
		l.natt, l.nattLast = *nattFlagga, true
	}
	l.niva = *niva
	for _, typ := range strings.Split(*ge, ",") {
		if typ = strings.TrimSpace(typ); typ == "" {
			continue
		}
		if d.foremalstyp(typ) == nil {
			fmt.Fprintf(os.Stderr, "-ge: föremålet %q finns inte\n", typ)
			os.Exit(2)
		}
		l.ge = append(l.ge, typ)
	}
	k := grund.NyKvall(l, l.regler(0), *fro)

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
	fmt.Printf("Öppna http://localhost:%s/ för att spela.\n", port)
	fmt.Println("Stäng kvällen med Ctrl+C.")
	if *oppna {
		if err := exec.Command("open", "http://localhost:"+port+"/").Start(); err != nil {
			fmt.Println("Kunde inte öppna webbläsaren.")
		}
	}
	if err := srv.Lyssna(*addr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
