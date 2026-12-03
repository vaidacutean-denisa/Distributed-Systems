// protocolul remote-write sincron
// n noduri: nodul 0 principal, restul de backup; fiecare nod retine o replica locala a unei variabile intregi x

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Message struct {
	val int
	op string				// operatia asociata: write, update sau ack
	senderId int
}
type Node struct {
	id int
	x int
	isLeader bool
	inbox chan Message		// prin inbox trimit notificare de write catre nodul principal / notificare de update catre backup-uri
	ack chan Message		// nodurile backup confirma; liderul citeste din ack
	done chan struct{}		// fiecare nod trimite notificare de finalizare a scrierii; citeste nodul care a trimis cererea de write
}

// notifica nodul principal de modificarea valorii x (chiar daca id=0, gestionez logica in functia separata)
func ProcessWrite(nodes []Node, id int, val int, wg *sync.WaitGroup) {
	defer wg.Done()
	nodes[0].inbox <- Message{
		val,
		"write",
		id,
	}

	// asteapta finalizarea scrierii; altfel iese din functie, marcheaza wg.done ca si cum scrierea s-ar fi efectuat cu succes
	<-nodes[id].done
}

func ProcessBackup(nodes []Node, id int) {
	for msg := range nodes[id].inbox {
		// actualizez replica locala si trimit ack la lider
		if msg.op == "update" {
			nodes[id].x = msg.val

			nodes[0].ack <- Message {
				msg.val,
				"ack",
				id,
			}
		}
	}
}

func ProcessLeader(nodes []Node) {
	for msg := range nodes[0].inbox {
		// daca primeste mesaj write, actualizeaza valoarea lui x
		if msg.op == "write" {
			nodes[0].x = msg.val

			// trimite notificare de update catre toate backup-urile
			for i := 1; i < len(nodes); i++ {
				nodes[i].inbox <- Message {
					msg.val,
					"update",
					0,
				}
			}

			// asteapta confirmarea
			for i := 1; i < len(nodes); i++ {
				<-nodes[0].ack
			}

			// notifica sender-ul ca scrierea s-a finalizat (mesaj gol)
			nodes[msg.senderId].done <- struct{}{}
		}
	}
}

func main() {
	file, err := os.Open("ex1.txt")
	if err != nil { fmt.Println(err) }

	scanner := bufio.NewScanner(file)
	scanner.Scan()

	values := strings.Fields(scanner.Text())
	n, _ := strconv.Atoi(values[0])
	m, _ := strconv.Atoi(values[1])

	nodes := make([]Node, n)

	for i := 0; i < n; i++ {
		nodes[i] = Node{
			i,
			0,
			i == 0,
			make(chan Message, n),
			make(chan Message, n),
			make(chan struct{}, 1),
		}
	}

	go ProcessLeader(nodes)
	for i := 1; i < len(nodes); i++ {
		go ProcessBackup(nodes, i)
	}

	var wg sync.WaitGroup
	for i := 0; i < m; i++ {
		scanner.Scan()
		values := strings.Fields(scanner.Text())
		op := values[0]
		id, _ := strconv.Atoi(values[1])

		if op == "R" {
			fmt.Println(nodes[id].x)
		} else {
			val, _ := strconv.Atoi(values[2])
			wg.Add(1)
			go ProcessWrite(nodes, id, val, &wg)
		}
		wg.Wait()
	}
}