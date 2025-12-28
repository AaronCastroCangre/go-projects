// Package main demonstrates the Composite pattern
// Composite treats individual objects and compositions uniformly
package main

import (
	"fmt"
	"strings"
)

// ===================
// Component Interface
// ===================

// FileSystemComponent represents both files and directories
type FileSystemComponent interface {
	GetName() string
	GetSize() int64
	Display(indent string)
	IsComposite() bool
}

// ===================
// Leaf
// ===================

// File is a leaf component
type File struct {
	name string
	size int64
}

func NewFile(name string, size int64) *File {
	return &File{name: name, size: size}
}

func (f *File) GetName() string {
	return f.name
}

func (f *File) GetSize() int64 {
	return f.size
}

func (f *File) Display(indent string) {
	fmt.Printf("%s- %s (%d bytes)\n", indent, f.name, f.size)
}

func (f *File) IsComposite() bool {
	return false
}

// ===================
// Composite
// ===================

// Directory is a composite component
type Directory struct {
	name     string
	children []FileSystemComponent
}

func NewDirectory(name string) *Directory {
	return &Directory{
		name:     name,
		children: []FileSystemComponent{},
	}
}

func (d *Directory) GetName() string {
	return d.name
}

func (d *Directory) GetSize() int64 {
	var total int64
	for _, child := range d.children {
		total += child.GetSize()
	}
	return total
}

func (d *Directory) Display(indent string) {
	fmt.Printf("%s+ %s/ (%d bytes total)\n", indent, d.name, d.GetSize())
	for _, child := range d.children {
		child.Display(indent + "  ")
	}
}

func (d *Directory) IsComposite() bool {
	return true
}

func (d *Directory) Add(component FileSystemComponent) {
	d.children = append(d.children, component)
}

func (d *Directory) Remove(name string) {
	for i, child := range d.children {
		if child.GetName() == name {
			d.children = append(d.children[:i], d.children[i+1:]...)
			return
		}
	}
}

func (d *Directory) GetChildren() []FileSystemComponent {
	return d.children
}

// ===================
// Organization Hierarchy
// ===================

// Employee interface for organization
type Employee interface {
	GetName() string
	GetSalary() float64
	GetRole() string
	Display(indent string)
	IsManager() bool
}

// Developer is a leaf employee
type Developer struct {
	name   string
	salary float64
	role   string
}

func NewDeveloper(name string, salary float64) *Developer {
	return &Developer{name: name, salary: salary, role: "Developer"}
}

func (d *Developer) GetName() string    { return d.name }
func (d *Developer) GetSalary() float64 { return d.salary }
func (d *Developer) GetRole() string    { return d.role }
func (d *Developer) IsManager() bool    { return false }

func (d *Developer) Display(indent string) {
	fmt.Printf("%s- %s (%s, $%.2f)\n", indent, d.name, d.role, d.salary)
}

// Designer is a leaf employee
type Designer struct {
	name   string
	salary float64
	role   string
}

func NewDesigner(name string, salary float64) *Designer {
	return &Designer{name: name, salary: salary, role: "Designer"}
}

func (d *Designer) GetName() string    { return d.name }
func (d *Designer) GetSalary() float64 { return d.salary }
func (d *Designer) GetRole() string    { return d.role }
func (d *Designer) IsManager() bool    { return false }

func (d *Designer) Display(indent string) {
	fmt.Printf("%s- %s (%s, $%.2f)\n", indent, d.name, d.role, d.salary)
}

// Manager is a composite employee
type Manager struct {
	name    string
	salary  float64
	role    string
	reports []Employee
}

func NewManager(name string, salary float64) *Manager {
	return &Manager{
		name:    name,
		salary:  salary,
		role:    "Manager",
		reports: []Employee{},
	}
}

func (m *Manager) GetName() string { return m.name }
func (m *Manager) GetRole() string { return m.role }
func (m *Manager) IsManager() bool { return true }

func (m *Manager) GetSalary() float64 {
	return m.salary
}

func (m *Manager) GetTotalCost() float64 {
	total := m.salary
	for _, report := range m.reports {
		if mgr, ok := report.(*Manager); ok {
			total += mgr.GetTotalCost()
		} else {
			total += report.GetSalary()
		}
	}
	return total
}

func (m *Manager) Display(indent string) {
	fmt.Printf("%s+ %s (%s, $%.2f, Team Cost: $%.2f)\n",
		indent, m.name, m.role, m.salary, m.GetTotalCost())
	for _, report := range m.reports {
		report.Display(indent + "  ")
	}
}

func (m *Manager) Add(employee Employee) {
	m.reports = append(m.reports, employee)
}

func (m *Manager) GetReports() []Employee {
	return m.reports
}

// ===================
// Menu Component
// ===================

// MenuComponent represents menu items and submenus
type MenuComponent interface {
	GetName() string
	GetPrice() float64
	Display(indent string)
	IsCategory() bool
}

// MenuItem is a leaf
type MenuItem struct {
	name        string
	description string
	price       float64
	vegetarian  bool
}

func NewMenuItem(name, description string, price float64, vegetarian bool) *MenuItem {
	return &MenuItem{
		name:        name,
		description: description,
		price:       price,
		vegetarian:  vegetarian,
	}
}

func (m *MenuItem) GetName() string    { return m.name }
func (m *MenuItem) GetPrice() float64  { return m.price }
func (m *MenuItem) IsCategory() bool   { return false }
func (m *MenuItem) IsVegetarian() bool { return m.vegetarian }

func (m *MenuItem) Display(indent string) {
	veg := ""
	if m.vegetarian {
		veg = " (V)"
	}
	fmt.Printf("%s- %s%s: %s - $%.2f\n", indent, m.name, veg, m.description, m.price)
}

// MenuCategory is a composite
type MenuCategory struct {
	name  string
	items []MenuComponent
}

func NewMenuCategory(name string) *MenuCategory {
	return &MenuCategory{
		name:  name,
		items: []MenuComponent{},
	}
}

func (m *MenuCategory) GetName() string  { return m.name }
func (m *MenuCategory) IsCategory() bool { return true }

func (m *MenuCategory) GetPrice() float64 {
	var total float64
	for _, item := range m.items {
		total += item.GetPrice()
	}
	return total
}

func (m *MenuCategory) Display(indent string) {
	fmt.Printf("%s[%s]\n", indent, strings.ToUpper(m.name))
	for _, item := range m.items {
		item.Display(indent + "  ")
	}
}

func (m *MenuCategory) Add(item MenuComponent) {
	m.items = append(m.items, item)
}

func (m *MenuCategory) GetItems() []MenuComponent {
	return m.items
}

// ===================
// Graphics Example
// ===================

// Graphic represents drawable components
type Graphic interface {
	Draw() string
	Move(x, y int)
	GetPosition() (int, int)
}

// Circle is a leaf graphic
type Circle struct {
	x, y   int
	radius int
}

func NewCircle(x, y, radius int) *Circle {
	return &Circle{x: x, y: y, radius: radius}
}

func (c *Circle) Draw() string {
	return fmt.Sprintf("Circle at (%d,%d) with radius %d", c.x, c.y, c.radius)
}

func (c *Circle) Move(x, y int) {
	c.x += x
	c.y += y
}

func (c *Circle) GetPosition() (int, int) {
	return c.x, c.y
}

// Rectangle is a leaf graphic
type Rectangle struct {
	x, y          int
	width, height int
}

func NewRectangle(x, y, width, height int) *Rectangle {
	return &Rectangle{x: x, y: y, width: width, height: height}
}

func (r *Rectangle) Draw() string {
	return fmt.Sprintf("Rectangle at (%d,%d) with size %dx%d", r.x, r.y, r.width, r.height)
}

func (r *Rectangle) Move(x, y int) {
	r.x += x
	r.y += y
}

func (r *Rectangle) GetPosition() (int, int) {
	return r.x, r.y
}

// GraphicGroup is a composite graphic
type GraphicGroup struct {
	name     string
	graphics []Graphic
}

func NewGraphicGroup(name string) *GraphicGroup {
	return &GraphicGroup{
		name:     name,
		graphics: []Graphic{},
	}
}

func (g *GraphicGroup) Draw() string {
	lines := []string{fmt.Sprintf("Group '%s':", g.name)}
	for _, graphic := range g.graphics {
		lines = append(lines, "  "+graphic.Draw())
	}
	return strings.Join(lines, "\n")
}

func (g *GraphicGroup) Move(x, y int) {
	for _, graphic := range g.graphics {
		graphic.Move(x, y)
	}
}

func (g *GraphicGroup) GetPosition() (int, int) {
	if len(g.graphics) == 0 {
		return 0, 0
	}
	return g.graphics[0].GetPosition()
}

func (g *GraphicGroup) Add(graphic Graphic) {
	g.graphics = append(g.graphics, graphic)
}

func (g *GraphicGroup) GetGraphics() []Graphic {
	return g.graphics
}

func main() {
	fmt.Println("=== Composite Pattern ===")
	fmt.Println("Treat individual objects and compositions uniformly")
	fmt.Println()

	// ===================
	// File System Example
	// ===================
	fmt.Println("=== File System ===")

	root := NewDirectory("root")

	docs := NewDirectory("documents")
	docs.Add(NewFile("resume.pdf", 102400))
	docs.Add(NewFile("cover_letter.docx", 51200))

	photos := NewDirectory("photos")
	photos.Add(NewFile("vacation.jpg", 2048000))
	photos.Add(NewFile("family.png", 1024000))

	work := NewDirectory("work")
	work.Add(NewFile("project.go", 10240))
	work.Add(NewFile("readme.md", 2048))

	root.Add(docs)
	root.Add(photos)
	root.Add(work)
	root.Add(NewFile("config.yaml", 512))

	root.Display("")

	// ===================
	// Organization Example
	// ===================
	fmt.Println("\n=== Organization Hierarchy ===")

	ceo := NewManager("John CEO", 200000)

	techManager := NewManager("Alice Tech", 150000)
	techManager.Add(NewDeveloper("Bob Dev", 100000))
	techManager.Add(NewDeveloper("Carol Dev", 95000))
	techManager.Add(NewDesigner("Dave Design", 90000))

	salesManager := NewManager("Eve Sales", 140000)
	salesManager.Add(NewDeveloper("Frank Dev", 85000))

	ceo.Add(techManager)
	ceo.Add(salesManager)

	ceo.Display("")

	// ===================
	// Restaurant Menu Example
	// ===================
	fmt.Println("\n=== Restaurant Menu ===")

	menu := NewMenuCategory("Main Menu")

	breakfast := NewMenuCategory("Breakfast")
	breakfast.Add(NewMenuItem("Pancakes", "Fluffy stack with syrup", 8.99, true))
	breakfast.Add(NewMenuItem("Eggs Benedict", "Classic with hollandaise", 12.99, true))
	breakfast.Add(NewMenuItem("Bacon & Eggs", "Farm fresh", 10.99, false))

	lunch := NewMenuCategory("Lunch")
	lunch.Add(NewMenuItem("Caesar Salad", "Crisp romaine", 9.99, true))
	lunch.Add(NewMenuItem("Club Sandwich", "Triple decker", 11.99, false))

	drinks := NewMenuCategory("Drinks")
	drinks.Add(NewMenuItem("Coffee", "Fresh brewed", 2.99, true))
	drinks.Add(NewMenuItem("Orange Juice", "Fresh squeezed", 3.99, true))

	menu.Add(breakfast)
	menu.Add(lunch)
	menu.Add(drinks)

	menu.Display("")

	// ===================
	// Graphics Example
	// ===================
	fmt.Println("\n=== Graphics ===")

	scene := NewGraphicGroup("Scene")

	house := NewGraphicGroup("House")
	house.Add(NewRectangle(100, 100, 200, 150))
	house.Add(NewCircle(150, 80, 30)) // Chimney smoke

	garden := NewGraphicGroup("Garden")
	garden.Add(NewCircle(50, 300, 20))  // Bush
	garden.Add(NewCircle(80, 310, 25))  // Bush
	garden.Add(NewCircle(300, 290, 30)) // Tree

	scene.Add(house)
	scene.Add(garden)

	fmt.Println(scene.Draw())

	fmt.Println("\nAfter moving scene by (50, 50):")
	scene.Move(50, 50)
	fmt.Println(scene.Draw())
}
