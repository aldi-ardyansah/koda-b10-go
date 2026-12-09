package minitask10

import "fmt"

type Message struct {
	Sender  string
	Content string
}

func sendMessage(ch chan<- Message, msg Message) {
	ch <- msg
}

func whiteboard(ch <-chan Message) {
	fmt.Println("===== PAPAN TULIS KELUARGA =====")
	for msg := range ch {
		fmt.Printf("[%s]: %s\n", msg.Sender, msg.Content)
	}
	fmt.Println("================================")
}

func Channel() {
	ch := make(chan Message)

	messages := []Message{
		{"Ayah", "Jangan lupa kunci pintu pagar nanti malam."},
		{"Ibu", "Sayur asem ada di meja makan."},
		{"Kakak", "Aku pulang agak telat, ada kerja kelompok."},
		{"Adik", "Kak, tolong belikan tisu kalau lewat Alfamart."},
	}

	go func() {
		for _, msg := range messages {
			sendMessage(ch, msg)
		}
		close(ch)
	}()

	whiteboard(ch)
}
