package minitask9

import (
	"fmt"
	"sync"
	"time"
)

func wakeUp()      { time.Sleep(200 * time.Millisecond); fmt.Println("Wake Up") }
func morningPray() { time.Sleep(200 * time.Millisecond); fmt.Println("Morning Pray") }
func takeABath()   { time.Sleep(200 * time.Millisecond); fmt.Println("Take a Bath") }
func breakFast()   { time.Sleep(200 * time.Millisecond); fmt.Println("Breakfast") }

func DailyRoutine() {
	var wg sync.WaitGroup

	tasks := []func(){
		wakeUp,
		morningPray,
		takeABath,
		breakFast,
	}

	for _, task := range tasks {
		wg.Go(task)
	}

	wg.Wait()
	fmt.Println("Berangkat Kerja")
}
