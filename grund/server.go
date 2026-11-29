//go:build !js

package grund

// Den lokala servern: kvällen som ett Go-program på spelledarens dator,
// för att prova och utveckla utan skalet. Den lämnar ut den byggda
// klienten (klient/dist) från disk och tar emot sidorna på /ws. Allt annat
// som spelet behöver läggs på Mux.

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// Server är den lokala servern.
type Server struct {
	Kvall *Kvall
	Mux   *http.ServeMux
	// Stangd körs när kvällen har stängt, innan programmet avslutas.
	Stangd func()
	stang  func()
}

// NyServer ger en server för kvällen k, med klienten ur mappen klient.
func NyServer(k *Kvall, klient string) *Server {
	s := &Server{Kvall: k, Mux: http.NewServeMux()}
	filer := http.FileServer(http.Dir(klient))
	s.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(filepath.Join(klient, "index.html")); err != nil {
			http.Error(w, "Klienten är inte byggd. Kör: cd klient && npm install && npm run bygg", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		filer.ServeHTTP(w, r)
	})
	s.Mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		a, err := Uppgradera(w, r)
		if err != nil {
			return
		}
		k.Betjana(a, ArLokal(r))
	})
	s.stang = sync.OnceFunc(func() {
		fmt.Println("\nKvällen stänger ...")
		k.Gor(k.Stang)
		time.Sleep(1500 * time.Millisecond) // låt beskedet nå fram
		if s.Stangd != nil {
			s.Stangd()
		}
		fmt.Println("Kvällen är stängd.")
		os.Exit(0)
	})
	return s
}

// Stang stänger kvällen och avslutar programmet, som Ctrl+C.
func (s *Server) Stang() { go s.stang() }

// Lyssna lyssnar på addr tills kvällen stängs, med knappen på värdsidan
// eller Ctrl+C. Ett andra Ctrl+C avslutar direkt.
func (s *Server) Lyssna(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			return fmt.Errorf("adressen %s används redan, prova en annan port", addr)
		}
		return err
	}
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		s.Stang()
		<-sig
		os.Exit(1)
	}()
	return http.Serve(ln, s.Mux)
}

// LanAdresser ger datorns adresser i det lokala nätet, för att en telefon
// på samma wifi ska hitta servern.
func LanAdresser() []string {
	var ut []string
	adresser, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	for _, a := range adresser {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil && n.IP.IsPrivate() {
			ut = append(ut, n.IP.String())
		}
	}
	return ut
}
