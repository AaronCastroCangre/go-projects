package main

import (
	"strings"
	"testing"
)

func TestFile(t *testing.T) {
	file := NewFile("test.txt", 1024)

	if file.GetName() != "test.txt" {
		t.Errorf("GetName() = %q; want 'test.txt'", file.GetName())
	}

	if file.GetSize() != 1024 {
		t.Errorf("GetSize() = %d; want 1024", file.GetSize())
	}

	if file.IsComposite() {
		t.Error("File should not be composite")
	}
}

func TestDirectory(t *testing.T) {
	dir := NewDirectory("docs")

	if dir.GetName() != "docs" {
		t.Errorf("GetName() = %q; want 'docs'", dir.GetName())
	}

	if !dir.IsComposite() {
		t.Error("Directory should be composite")
	}
}

func TestDirectoryAdd(t *testing.T) {
	dir := NewDirectory("root")
	file := NewFile("test.txt", 100)

	dir.Add(file)

	children := dir.GetChildren()
	if len(children) != 1 {
		t.Errorf("expected 1 child, got %d", len(children))
	}
}

func TestDirectoryRemove(t *testing.T) {
	dir := NewDirectory("root")
	dir.Add(NewFile("a.txt", 100))
	dir.Add(NewFile("b.txt", 200))

	dir.Remove("a.txt")

	children := dir.GetChildren()
	if len(children) != 1 {
		t.Errorf("expected 1 child, got %d", len(children))
	}

	if children[0].GetName() != "b.txt" {
		t.Error("wrong file removed")
	}
}

func TestDirectoryGetSize(t *testing.T) {
	root := NewDirectory("root")
	root.Add(NewFile("a.txt", 100))
	root.Add(NewFile("b.txt", 200))

	subdir := NewDirectory("sub")
	subdir.Add(NewFile("c.txt", 300))
	root.Add(subdir)

	total := root.GetSize()
	if total != 600 {
		t.Errorf("GetSize() = %d; want 600", total)
	}
}

func TestDeveloper(t *testing.T) {
	dev := NewDeveloper("John", 100000)

	if dev.GetName() != "John" {
		t.Errorf("GetName() = %q; want 'John'", dev.GetName())
	}

	if dev.GetSalary() != 100000 {
		t.Errorf("GetSalary() = %.2f; want 100000", dev.GetSalary())
	}

	if dev.GetRole() != "Developer" {
		t.Errorf("GetRole() = %q; want 'Developer'", dev.GetRole())
	}

	if dev.IsManager() {
		t.Error("Developer should not be manager")
	}
}

func TestDesigner(t *testing.T) {
	designer := NewDesigner("Jane", 90000)

	if designer.GetRole() != "Designer" {
		t.Errorf("GetRole() = %q; want 'Designer'", designer.GetRole())
	}

	if designer.IsManager() {
		t.Error("Designer should not be manager")
	}
}

func TestManager(t *testing.T) {
	manager := NewManager("Boss", 150000)

	if !manager.IsManager() {
		t.Error("Manager should be manager")
	}

	if manager.GetRole() != "Manager" {
		t.Errorf("GetRole() = %q; want 'Manager'", manager.GetRole())
	}
}

func TestManagerTotalCost(t *testing.T) {
	manager := NewManager("Boss", 100000)
	manager.Add(NewDeveloper("Dev1", 50000))
	manager.Add(NewDeveloper("Dev2", 50000))

	cost := manager.GetTotalCost()
	if cost != 200000 {
		t.Errorf("GetTotalCost() = %.2f; want 200000", cost)
	}
}

func TestManagerNestedTotalCost(t *testing.T) {
	ceo := NewManager("CEO", 200000)

	techLead := NewManager("Tech Lead", 150000)
	techLead.Add(NewDeveloper("Dev", 100000))

	ceo.Add(techLead)

	cost := ceo.GetTotalCost()
	if cost != 450000 {
		t.Errorf("GetTotalCost() = %.2f; want 450000", cost)
	}
}

func TestMenuItem(t *testing.T) {
	item := NewMenuItem("Burger", "Delicious", 9.99, false)

	if item.GetName() != "Burger" {
		t.Errorf("GetName() = %q; want 'Burger'", item.GetName())
	}

	if item.GetPrice() != 9.99 {
		t.Errorf("GetPrice() = %.2f; want 9.99", item.GetPrice())
	}

	if item.IsVegetarian() {
		t.Error("Burger should not be vegetarian")
	}

	if item.IsCategory() {
		t.Error("MenuItem should not be category")
	}
}

func TestMenuItemVegetarian(t *testing.T) {
	item := NewMenuItem("Salad", "Fresh", 7.99, true)

	if !item.IsVegetarian() {
		t.Error("Salad should be vegetarian")
	}
}

func TestMenuCategory(t *testing.T) {
	category := NewMenuCategory("Lunch")

	if !category.IsCategory() {
		t.Error("MenuCategory should be category")
	}

	if category.GetName() != "Lunch" {
		t.Errorf("GetName() = %q; want 'Lunch'", category.GetName())
	}
}

func TestMenuCategoryPrice(t *testing.T) {
	category := NewMenuCategory("Menu")
	category.Add(NewMenuItem("Item1", "Desc", 10.00, false))
	category.Add(NewMenuItem("Item2", "Desc", 5.00, true))

	price := category.GetPrice()
	if price != 15.00 {
		t.Errorf("GetPrice() = %.2f; want 15.00", price)
	}
}

func TestNestedMenuCategory(t *testing.T) {
	mainMenu := NewMenuCategory("Main")

	breakfast := NewMenuCategory("Breakfast")
	breakfast.Add(NewMenuItem("Eggs", "Fresh", 5.00, true))

	mainMenu.Add(breakfast)

	items := mainMenu.GetItems()
	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}
}

func TestCircle(t *testing.T) {
	circle := NewCircle(10, 20, 5)

	draw := circle.Draw()
	if !strings.Contains(draw, "Circle") {
		t.Error("Draw should contain Circle")
	}

	x, y := circle.GetPosition()
	if x != 10 || y != 20 {
		t.Errorf("GetPosition() = (%d, %d); want (10, 20)", x, y)
	}
}

func TestCircleMove(t *testing.T) {
	circle := NewCircle(10, 20, 5)
	circle.Move(5, 10)

	x, y := circle.GetPosition()
	if x != 15 || y != 30 {
		t.Errorf("GetPosition() = (%d, %d); want (15, 30)", x, y)
	}
}

func TestRectangle(t *testing.T) {
	rect := NewRectangle(10, 20, 100, 50)

	draw := rect.Draw()
	if !strings.Contains(draw, "Rectangle") {
		t.Error("Draw should contain Rectangle")
	}

	x, y := rect.GetPosition()
	if x != 10 || y != 20 {
		t.Errorf("GetPosition() = (%d, %d); want (10, 20)", x, y)
	}
}

func TestGraphicGroup(t *testing.T) {
	group := NewGraphicGroup("TestGroup")

	draw := group.Draw()
	if !strings.Contains(draw, "TestGroup") {
		t.Error("Draw should contain group name")
	}
}

func TestGraphicGroupAdd(t *testing.T) {
	group := NewGraphicGroup("Group")
	group.Add(NewCircle(0, 0, 10))
	group.Add(NewRectangle(0, 0, 20, 20))

	graphics := group.GetGraphics()
	if len(graphics) != 2 {
		t.Errorf("expected 2 graphics, got %d", len(graphics))
	}
}

func TestGraphicGroupMove(t *testing.T) {
	group := NewGraphicGroup("Group")
	circle := NewCircle(10, 10, 5)
	rect := NewRectangle(20, 20, 50, 50)

	group.Add(circle)
	group.Add(rect)

	group.Move(5, 5)

	cx, cy := circle.GetPosition()
	if cx != 15 || cy != 15 {
		t.Errorf("Circle position = (%d, %d); want (15, 15)", cx, cy)
	}

	rx, ry := rect.GetPosition()
	if rx != 25 || ry != 25 {
		t.Errorf("Rectangle position = (%d, %d); want (25, 25)", rx, ry)
	}
}

func TestGraphicGroupGetPosition(t *testing.T) {
	group := NewGraphicGroup("Group")

	// Empty group
	x, y := group.GetPosition()
	if x != 0 || y != 0 {
		t.Errorf("Empty group position = (%d, %d); want (0, 0)", x, y)
	}

	// With graphics
	group.Add(NewCircle(50, 60, 10))
	x, y = group.GetPosition()
	if x != 50 || y != 60 {
		t.Errorf("Group position = (%d, %d); want (50, 60)", x, y)
	}
}

func TestNestedGraphicGroups(t *testing.T) {
	outer := NewGraphicGroup("Outer")
	inner := NewGraphicGroup("Inner")
	inner.Add(NewCircle(0, 0, 10))
	outer.Add(inner)

	draw := outer.Draw()
	if !strings.Contains(draw, "Outer") {
		t.Error("Draw should contain Outer")
	}
	if !strings.Contains(draw, "Inner") {
		t.Error("Draw should contain Inner")
	}
}

// Benchmark

func BenchmarkDirectoryGetSize(b *testing.B) {
	root := NewDirectory("root")
	for i := 0; i < 100; i++ {
		root.Add(NewFile("file", 1000))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		root.GetSize()
	}
}

func BenchmarkManagerGetTotalCost(b *testing.B) {
	ceo := NewManager("CEO", 200000)
	for i := 0; i < 50; i++ {
		ceo.Add(NewDeveloper("Dev", 100000))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ceo.GetTotalCost()
	}
}

func BenchmarkGraphicGroupDraw(b *testing.B) {
	group := NewGraphicGroup("Group")
	for i := 0; i < 100; i++ {
		group.Add(NewCircle(i, i, 10))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		group.Draw()
	}
}
