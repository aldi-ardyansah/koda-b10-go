package minitask9

import (
	"fmt"
	"sync"
	"time"
)

func wakeUp() {
	time.Sleep(time.Millisecond * 200)
	fmt.Println("Wake Up")
}

func morningPray() {
	time.Sleep(time.Millisecond * 200)
	fmt.Println("Morning Pray")
}

func takeABath() {
	time.Sleep(time.Millisecond * 200)
	fmt.Println("Take a Bath")
}

func breakFast() {
	time.Sleep(time.Millisecond * 200)
	fmt.Println("Breakfast")
}

func DailyRoutine() {
	var wg sync.WaitGroup

	wg.Go(func() {
		wakeUp()
	})

	wg.Go(func() {
		morningPray()
	})

	wg.Go(func() {
		takeABath()
	})

	wg.Go(func() {
		breakFast()
	})

	wg.Wait()

	fmt.Println("Berangkat Kerja")
}
