package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Msg struct {
	val int
	op string
	senderId int
}

type Replica struct {
	id int
	x int
	leaderId int
	inbox chan Msg			// cerere de write, sync, transfer, update lider sau valoare
	reply chan Msg			// ack, transfer ack
}

// fiecare replica asculta pe inbox
func ProcessReplica(nodes []Replica, id int, done chan struct{}) {
	for msg := range nodes[id].inbox {
		switch msg.op {

		// daca nodul curent primeste operatie de scriere de la client si nu este lider ->
		case "write":
			if nodes[id].leaderId != id {
				// trimite cerere vechiului lider pentru valoarea lui x
				old := nodes[id].leaderId
				nodes[old].inbox <- Msg {
					0,
					"transfer",
					id,
				}

				// asteapta raspunsul
				reply := <-nodes[id].reply
				nodes[id].x = reply.val

				// trimite notificare fiecarei replici sa-si actualizeze liderul in starea interna
				for i := 0; i < len(nodes); i++ {
					if i != id {
						nodes[i].inbox <- Msg {
							id,
							"update_leader",
							id,
						}
					}
				}
				// asteapta raspunsul lor
				for i := 0; i < len(nodes) - 1; i++ {
					<- nodes[id].reply
				}
				nodes[id].leaderId = id
			}
			// nodul curent modifica valoarea lui x, fara a notifica si backup-urile
			nodes[id].x = msg.val
			done <- struct{}{}

		// nodul curent primeste cerere de transfer -> trimite inapoi valoarea lui x (statutul de lider se modifica in write)
		case "transfer":
			senderId := msg.senderId
			nodes[senderId].reply <- Msg{
				nodes[id].x,
				"transfer_ack",
				id,
			}

		// replicile secundare primesc notificare sa si modifice liderul in starea interna
		case "update_leader":
			nodes[id].leaderId = msg.val
			senderId := msg.senderId
			nodes[senderId].reply <- Msg{
				0,
				"ack",
				id,
			}

		// nodul principal propaga valoarea si asteapta ack-urile
		case "sync":
			for i := 0; i < len(nodes); i++ {
				if i != id {
					nodes[i].inbox <- Msg{
						nodes[id].x,
						"update_val",
						id,
					}
				}
			}
			for i := 0; i < len(nodes) - 1; i++ {
				<-nodes[id].reply
			}
			done <- struct{}{}

		// nodurile secundare actualizeaza valoarea lui x in starea interna
		case "update_val":
			nodes[id].x = msg.val
			senderId := msg.senderId
			nodes[senderId].reply <- Msg{
				msg.val,
				"ack",
				id,
			}
		}
	}
}

func main() {
	file, err := os.Open("ex2.txt")
	if err != nil { fmt.Println(err) }

	scanner := bufio.NewScanner(file)
	scanner.Scan()

	values := strings.Fields(scanner.Text())
	n, _ := strconv.Atoi(values[0])
	m, _ := strconv.Atoi(values[1])

	nodes := make([]Replica, n)
	for i := 0; i < n; i++ {
		nodes[i] = Replica {
			i,
			0,
			0,
			make(chan Msg, n),
			make(chan Msg, n),
		}
	}

	done := make(chan struct{})
	for i := 0; i < n; i++ {
		go ProcessReplica(nodes, i, done)
	}

	for i := 0; i < m; i++ {
		scanner.Scan()
		values := strings.Fields(scanner.Text())
		op := values[0]

		switch op {
		case "R":
			id, _ := strconv.Atoi(values[1])
			fmt.Println(nodes[id].x)

		case "W":
			id, _ := strconv.Atoi(values[1])
			val, _ := strconv.Atoi(values[2])
			nodes[id].inbox <- Msg{
				val,
				"write",
				-1,
			}
			<-done

		case "SYNC":
			leader := nodes[0].leaderId
			nodes[leader].inbox <- Msg {
				0,
				"sync",
				-1,
			}
			<-done
		}
	}
}