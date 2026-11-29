// Paketet grund är det som spelet bygger på och som inte vet något om
// spelet: anslutningarna, platserna, AI som tar över en frånvarande
// spelare, pausen, fröet, datafilerna med språk och kontroll, och bryggan
// till WebAssembly (docs/grunden.md).
//
// Ingenting i grund får importera något från spelet.
package grund
