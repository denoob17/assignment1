package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (fte FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-Time Employee: ID=%d, Name=%s, Monthly Salary=%.2f", fte.ID, fte.Name, fte.MonthlySalary)
}

func (pte PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-Time Employee: ID=%d, Name=%s, Hourly Rate=%.2f, Hours Worked=%.2f", pte.ID, pte.Name, pte.HourlyRate, pte.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func RunDemo() {
	c := NewCompany()
	fmt.Println(c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aida", MonthlySalary: 2000}))
	fmt.Println(c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 10, HoursWorked: 80}))
	fmt.Println(c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Dup", MonthlySalary: 1}))
	c.ListEmployees()
}