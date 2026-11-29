//go:build !js

package grund

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// provsocket är en enkel websocket-klient för testerna.
type provsocket struct {
	conn net.Conn
	br   *bufio.Reader
}

func oppnaSocket(t *testing.T, adress string) *provsocket {
	t.Helper()
	conn, err := net.Dial("tcp", strings.TrimPrefix(adress, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	nyckel := make([]byte, 16)
	rand.Read(nyckel)
	req := "GET /ws HTTP/1.1\r\nHost: x\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + base64.StdEncoding.EncodeToString(nyckel) + "\r\nSec-WebSocket-Version: 13\r\n\r\n"
	conn.Write([]byte(req))
	br := bufio.NewReader(conn)
	rad, _ := br.ReadString('\n')
	if !strings.Contains(rad, "101") {
		t.Fatalf("ingen uppgradering: %q", rad)
	}
	for {
		r, _ := br.ReadString('\n')
		if r == "\r\n" || r == "" {
			break
		}
	}
	return &provsocket{conn: conn, br: br}
}

func (s *provsocket) skicka(text string) {
	b := []byte(text)
	ram := []byte{0x81, 0x80 | byte(len(b))}
	mask := []byte{1, 2, 3, 4}
	ram = append(ram, mask...)
	for i, c := range b {
		ram = append(ram, c^mask[i%4])
	}
	s.conn.Write(ram)
}

func (s *provsocket) las(t *testing.T) map[string]any {
	t.Helper()
	s.conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var hdr [2]byte
	if _, err := io.ReadFull(s.br, hdr[:]); err != nil {
		t.Fatal(err)
	}
	n := int(hdr[1] & 0x7f)
	switch n {
	case 126:
		var b [2]byte
		io.ReadFull(s.br, b[:])
		n = int(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		io.ReadFull(s.br, b[:])
		n = int(binary.BigEndian.Uint64(b[:]))
	}
	b := make([]byte, n)
	io.ReadFull(s.br, b)
	var m map[string]any
	json.Unmarshal(b, &m)
	return m
}

// lasTill läser tills ett meddelande av typen typ kommer.
func (s *provsocket) lasTill(t *testing.T, typ string) map[string]any {
	t.Helper()
	for i := 0; i < 20; i++ {
		if m := s.las(t); m["t"] == typ {
			return m
		}
	}
	t.Fatalf("inget %s", typ)
	return nil
}

func TestServernHelaVagen(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<p>Djupet</p>"), 0o644)
	k := NyKvall(nyttProvspel(5), Regler{}, 1)
	srv := httptest.NewServer(NyServer(k, dir).Mux)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(b), "Djupet") || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("sidan: %q %v", b, resp.Header)
	}

	s := oppnaSocket(t, srv.URL)
	s.skicka(`{"t":"anslut"}`)
	plats := s.lasTill(t, "plats")
	nyckel, _ := plats["nyckel"].(string)
	if nyckel == "" {
		t.Fatal("ingen platsnyckel")
	}
	till := s.lasTill(t, "tillstand")
	g := till["grund"].(map[string]any)
	if g["fas"] != "lobby" || len(g["platser"].([]any)) != 1 {
		t.Fatalf("fel tillstånd: %v", g)
	}
	// Anslutningen kommer från den här datorn: den är spelledarens.
	if !g["platser"].([]any)[0].(map[string]any)["spelledare"].(bool) {
		t.Error("platsen är inte spelledarens")
	}
	s.conn.Close()

	// Samma nyckel i en ny anslutning ger samma plats.
	s2 := oppnaSocket(t, srv.URL)
	s2.skicka(`{"t":"anslut","nyckel":"` + nyckel + `"}`)
	if m := s2.lasTill(t, "plats"); m["nr"] != plats["nr"] || m["nyckel"] != nyckel {
		t.Fatalf("fick %v, ville ha plats %v", m, plats["nr"])
	}
}

func TestServernUtanKlient(t *testing.T) {
	k := NyKvall(nyttProvspel(5), Regler{}, 1)
	srv := httptest.NewServer(NyServer(k, t.TempDir()).Mux)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status %d utan byggd klient", resp.StatusCode)
	}
}

func TestAtgardKraverSpelledaren(t *testing.T) {
	h := Atgard(func(w http.ResponseWriter, r *http.Request) { SkrivJSON(w, 200, map[string]bool{"ok": true}) })
	fall := []struct {
		namn   string
		adress string
		metod  string
		huvud  bool
		status int
	}{
		{"från spelledaren", "127.0.0.1:1", "POST", true, 200},
		{"utan huvudet", "127.0.0.1:1", "POST", false, 400},
		{"med GET", "127.0.0.1:1", "GET", true, 400},
		{"från en spelare", "192.0.2.1:1", "POST", true, 403},
	}
	for _, f := range fall {
		r := httptest.NewRequest(f.metod, "/spelledare/x", nil)
		r.RemoteAddr = f.adress
		if f.huvud {
			r.Header.Set(Spelledarhuvud, "1")
		}
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != f.status {
			t.Errorf("%s: %d, ville ha %d", f.namn, w.Code, f.status)
		}
	}
}

func TestInstallningarSparas(t *testing.T) {
	fil := filepath.Join(t.TempDir(), "Djupet", "installningar.json")
	var v struct{ AI int }
	if err := LasJSONFil(fil, &v); err != nil || v.AI != 0 {
		t.Fatalf("en fil som saknas: %v %v", v, err)
	}
	v.AI = 3
	if err := SparaJSONFil(fil, v); err != nil {
		t.Fatal(err)
	}
	var w struct{ AI int }
	if err := LasJSONFil(fil, &w); err != nil || w.AI != 3 {
		t.Fatalf("läste %v %v", w, err)
	}
}
