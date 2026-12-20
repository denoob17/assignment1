package company

import (
	"fmt"
)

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
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(e Employee) error {
	switch emp := e.(type) {
	case FullTimeEmployee:
		c.Employees[emp.ID] = emp
	case PartTimeEmployee:
		c.Employees[emp.ID] = emp
	default:
		return fmt.Errorf("unknown employee type")
	}
	return nil
}

func (c *Company) GetEmployeeDetails(id uint64) string {
	if emp, exists := c.Employees[id]; exists {
		return emp.GetDetails()
	}
	return "Employee not found"
}	