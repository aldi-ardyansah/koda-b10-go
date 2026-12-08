package minitask10

import (
	"fmt"
)

type Message struct {
	Sender  string
	Content string
}

func sendMessage(ch chan<- Message, sender string, content string) {
	ch <- Message{
		Sender:  sender,
		Content: content,
	}
}

func whiteboard(ch <-chan Message) {
	fmt.Println("===== PAPAN TULIS KELUARGA =====")
	for msg := range ch {
		fmt.Printf("[%s]: %s\n", msg.Sender, msg.Content)
	}
	fmt.Println("================================")
}

func Channel() {
	boardChannel := make(chan Message)

	messageList := []Message{
		{Sender: "Ayah", Content: "Jangan lupa kunci pintu pagar nanti malam."},
		{Sender: "Ibu", Content: "Sayur asem ada di meja makan."},
		{Sender: "Kakak", Content: "Aku pulang agak telat, ada kerja kelompok."},
		{Sender: "Adik", Content: "Kak, tolong belikan tisu kalau lewat Alfamart."},
	}

	go func() {
		for _, m := range messageList {
			sendMessage(boardChannel, m.Sender, m.Content)
		}
		close(boardChannel)
	}()

	whiteboard(boardChannel)
}
