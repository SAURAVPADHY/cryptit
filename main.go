package main

import (
	"fmt"

	"github.com/SAURAVPADHY/cryptit/decrypt"
	"github.com/SAURAVPADHY/cryptit/encrypt"
)

func main() {
	fmt.Println(encrypt.Nimbus("Kodekloud"))
	fmt.Println(decrypt.Nimbus("Nrghnorxg"))
}
