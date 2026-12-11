//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var messageBox = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")

func nativeMessage(title, text string, flags uintptr) uintptr {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	r, _, _ := messageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), flags|0x10000|0x40000)
	return r
}

func nativeConsent(origin, lang string) bool {
	messages := map[string]string{
		"fr": "Autoriser ce site à lire la progression de votre jeu Pokémon Boundless Black 2 ?\n\nLecture seule. Aucun fichier de jeu ne sera modifié.\n\nAcceptez uniquement si vous venez de cliquer sur Obtenir le code.",
		"en": "Allow this site to read your Pokémon Boundless Black 2 progress?\n\nRead only. No game files will be modified.\n\nAccept only if you just clicked Get code.",
		"it": "Consentire a questo sito di leggere i progressi di Pokémon Boundless Black 2?\n\nSola lettura. Nessun file di gioco verrà modificato.\n\nAccetta solo se hai appena selezionato Ottieni codice.",
		"es": "¿Permitir que este sitio lea tu progreso en Pokémon Boundless Black 2?\n\nSolo lectura. No se modificará ningún archivo del juego.\n\nAcepta solo si acabas de pulsar Obtener código.",
	}
	text, ok := messages[lang]
	if !ok {
		text = messages["en"]
	}
	// Yes/No, question, default No, foreground, topmost.
	return nativeMessage("BB2 Live Sync", origin+"\n\n"+text, 0x4|0x20|0x100) == 6
}
func startupError(text string) { nativeMessage("BB2 Live Sync", text, 0x10) }
