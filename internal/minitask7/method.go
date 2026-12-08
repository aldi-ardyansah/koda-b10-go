package minitask7

import "fmt"

type Person struct {
	Name    string
	Address string
	Phone   string
}

func NewPerson(name, address, phone string) *Person {
	return &Person{
		Name:    name,
		Address: address,
		Phone:   phone,
	}
}

func (p *Person) PrintPerson() {
	fmt.Printf("Name: %s, Address: %s, Phone: %s\n", p.Name, p.Address, p.Phone)
}

func (p *Person) GreetPerson() {
	fmt.Printf("Halo %s (%s) dari %s. Selamat datang!\n", p.Name, p.Phone, p.Address)
}

func (p *Person) ChangePerson(newName string) {
	p.Name = newName
}

func HandleGreet() {
	person := NewPerson("Aldi", "Subang", "08123456789")
	person.PrintPerson()
	person.GreetPerson()

	person.ChangePerson("Budi")
	person.PrintPerson()
	person.GreetPerson()
}
