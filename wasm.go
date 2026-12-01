//go:build js && wasm

package main

// Ormdjupet i skalet: samma lobby som med den lokala servern, men kvällen körs
// i en Web Worker i spelledarens flik (grund/wasm). Inställningarna sparas
// i skalets localStorage, och datafilerna är de inbyggda.

import (
	"encoding/json"
	"net/http"

	"djupet/grund"
	"djupet/grund/wasm"
)

const installningsnyckel = "djupet-installningar"

func main() {
	inst := standard
	if v, ok := wasm.LasLagring(installningsnyckel); ok && json.Unmarshal([]byte(v), &inst) != nil {
		inst = standard
	}
	inst = inst.normalisera()

	d, _, err := lasData("", inst.Sprak)
	if err != nil {
		wasm.Fel(err)
		return
	}
	l := nyLobby(d, 2)
	l.mote, l.personlighet = inst.Mote, inst.Personlighet
	l.natt = d.nattMinuter(inst.Natt)
	k := grund.NyKvall(l, l.regler(inst.Franvaro), 0)
	k.Gor(func() { l.sattSallskap(k, inst) })

	mux := http.NewServeMux()
	v := &vard{
		k: k, l: l, inst: inst, sida: true,
		spara: func(s Installningar) error {
			b, _ := json.Marshal(s)
			return wasm.SparaLagring(installningsnyckel, string(b))
		},
		adresser: func() []string { return []string{wasm.Adress()} },
		stang:    func() { wasm.Stang(k) },
	}
	v.rutter(mux)
	wasm.Kor(k, mux)
}
