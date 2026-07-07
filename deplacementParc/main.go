package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

// n: la taille du coté du quartier
// a: l'identifiant du bâtiment de Joseph
// b: l'identifiant du bâtiment de Robolide
func mouvementMinimum(n int, a int, b int) {
	/* TODO Afficher, sur une ligne, la distance minimale à parcourir pour
	   rejoindre Robolide.  */
	iA, iB := a-1, b-1
	xA, yA := iA%n, iA/n
	xB, yB := iB%n, iB/n

	distace := math.Abs(float64(xA-xB)) + math.Abs(float64(yA-yB))
	fmt.Println(int(distace))
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var n int
	scanner.Scan()
	n, _ = strconv.Atoi(scanner.Text())
	var a int
	scanner.Scan()
	a, _ = strconv.Atoi(scanner.Text())
	var b int
	scanner.Scan()
	b, _ = strconv.Atoi(scanner.Text())
	mouvementMinimum(n, a, b)
}
