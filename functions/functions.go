package functions

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	Id          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

const set = "Отложено" //ВСЕ ВОЗМОЖНЫЕ СТАТУСЫ ЗАДАЧ
const todo = "Выполняется"
const done = "Выполнено"

func CheckTaskFile() error { //ПРОВЕРЯЕТ НАЛИЧИЕ JSON ФАЙЛА, ЕСЛИ ЕГО НЕТ ТО СОЗДАЕТ ПУСТОЙ
	if _, err := os.Stat("tasktracker.json"); os.IsNotExist(err) {
		f, err := os.Create("tasktracker.json")
		if err != nil {
			return err
		}
		return f.Close()
	}
	return nil
}
func Help() { //ВЫЗЫВАЕТ СПИСОК ВСЕХ ДОСТУПНЫХ КОМАНД
	fmt.Println("Список доступных дейстий:")
	fmt.Println(" Добавить <Задача>")
	fmt.Println(" Удалить <ID>")
	fmt.Println(" Изменить <ID> <новое описание>")
	fmt.Println(" Отметь <ID> <\"1\" либо \"2\" либо \"3\"> (Отложено, Выполняется, Выполнено соответственно)")
	fmt.Println(" Список <\"0\" либо \"1\" либо \"2\" либо \"3\"> (Выводит Все, Отложенные, Выполняемые, Выполненные соответственно)")
	fmt.Println(" Help (Cписок команд)")
	fmt.Println(" Exit (Выход)")
}
func newtime() string { //ГЕНЕРАЦИЯ ВРЕМЕНИ
	now := time.Now()
	year, month, day := now.Date()
	hour, min, _ := now.Clock()
	return fmt.Sprintf("%02d.%02d.%d в %02d:%02d", day, month, year, hour, min)
}
func create(name string, id int) *Task { //КОНСТУКТОР СТРУКТУРЫ
	time := newtime()
	t := Task{
		Id:          id,
		Description: name,
		Status:      set,
		CreatedAt:   time,
		UpdatedAt:   time,
	}
	return &t
}
func loadTasks() ([]Task, error) { //ЧТЕНИЕ JSON ФАЙЛА В СЛАЙС СТРУКТУР
	data, err := os.ReadFile("tasktracker.json")
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return []Task{}, nil
	}
	var tasks []Task
	if err = json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}
func saveTasks(tasks []Task) error { //СОХРАНЕНИЕ СТРУКТУР ИЗ СЛАЙСА В JSON ФАЙЛ
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("tasktracker.json", data, 0644)
}
func Add(description string) { //ДОБАВЛЕНИЕ НОВОЙ ЗАДАЧИ
	tasks, err := loadTasks()
	if err != nil {
		fmt.Printf("Ошибка чтения файла: %v\n", err)
		return
	}
	newId := 1
	if len(tasks) > 0 {
		newId = tasks[len(tasks)-1].Id + 1
	}
	newTask := create(description, newId)
	tasks = append(tasks, *newTask)
	err = saveTasks(tasks)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Println("Задача успешно добавлена!")
}
func Delete(idstr string) { //УДАЛЕНИЕ СУЩЕСТВУЮЩЕЙ ЗАДАЧИ
	id, err := strconv.Atoi(idstr)
	if err != nil {
		fmt.Printf("Ошибка получения ID: %v\n", err)
		return
	}
	tasks, err := loadTasks()
	if err != nil {
		fmt.Printf("Ошибка чтения файла: %v\n", err)
		return
	}
	if len(tasks) == 0 {
		fmt.Println("Вы еще не создали ни одной задачи!")
		return
	}
	deleted := false
	for i := range tasks {
		if tasks[i].Id == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			deleted = true
			break
		}
	}
	if !deleted {
		fmt.Println("Задача под таким ID не найдена")
		return
	}
	err = saveTasks(tasks)
	if err != nil {
		fmt.Printf("Ошибка! %v\n", err)
		return
	}
	fmt.Println("Задача успешно удалена!")
}
func Update(idAndDescription string) { //ОБНОВЛЕНИЕ УЖЕ СУЩЕСТВУЮЩЕЙ ЗАДАЧИ
	words := strings.Fields(idAndDescription) //ПЕРВЫЙ ЭЛЕМЕНТ СЛАЙСА - ID, ОСТАЛЬНЫЕ - СЛОВА ИЗ НОВОГО ОПИСАНИЯ ЗАДАЧИ
	if len(words) < 2 {                       //ПРОВЕРЯЕМ, ЧТОБЫ ПОМИМО ID ПРИСУТСТВОВАЛО НОВОЕ ОПИСАНИЕ, ХОТЯ БЫ ИЗ ОДНОГО СЛОВА
		fmt.Println("Ошибка ввода: введите через пробел ID и новое описание задачи")
		return
	}
	id, err := strconv.Atoi(words[0])
	if err != nil {
		fmt.Printf("Ошибка получения ID: %v\n", err)
		return
	}
	description := strings.Join(words[1:], " ")
	tasks, err := loadTasks()
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	if len(tasks) == 0 {
		fmt.Println("Вы еще не создали ни одной задачи!")
		return
	}
	updated := false
	for i := range tasks {
		if tasks[i].Id == id {
			tasks[i].Description = description
			tasks[i].UpdatedAt = newtime()
			updated = true
			break
		}
	}
	if !updated {
		fmt.Println("Задача под таким ID не найдена!")
		return
	}
	err = saveTasks(tasks)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Println("Задача успешно обновлена!")
}
func Mark(idAndStatus string) { //ИЗМЕНЯЕТ СТАТУС УЖЕ СУЩЕСТВУЮЩЕЙ ЗАДАЧИ
	words := strings.Fields(idAndStatus)
	if len(words) < 2 {
		fmt.Println("Ошибка ввода: введите через пробел ID и новый статус задачи")
		return
	}
	id, err := strconv.Atoi(words[0])
	if err != nil {
		fmt.Printf("Ошибка получения ID: %v\n", err)
		return
	}
	var status string
	switch words[1] {
	case "1":
		status = set
	case "2":
		status = todo
	case "3":
		status = done
	default:
		fmt.Println("Несуществующий статус! Введите \"1\" либо \"2\" либо \"3\" (Отложено, Выполняется, Выполнено соответственно)")
		return
	}
	tasks, err := loadTasks()
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	if len(tasks) == 0 {
		fmt.Println("Вы еще не создали ни одной задачи!")
		return
	}
	statusUpdated := false
	for i := range tasks {
		if tasks[i].Id == id {
			tasks[i].Status = status
			tasks[i].UpdatedAt = newtime()
			statusUpdated = true
			break
		}
	}
	if !statusUpdated {
		fmt.Println("Задача под таким ID не найдена!")
		return
	}
	if err = saveTasks(tasks); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Println("Задача успешно обновлена!")
}
func List(numString string) {
	var newStatus string
	switch numString {
	case "1", "0":
		newStatus = set
	case "2":
		newStatus = todo
	case "3":
		newStatus = done
	default:
		fmt.Println("Пожалуйста, вводите только допустимые значения: \"1\" либо \"2\" либо \"3\" (Отложеные, Выполняемые, Выполненные соответственно)")
		return
	}
	tasks, err := loadTasks()
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	if len(tasks) == 0 {
		fmt.Println("Вы еще не создали ни одной задачи!")
		return
	}
	if numString == "0" {
		fmt.Println("Вот список всех созданных вами задач:")
		for i := range tasks {
			fmt.Printf(" ID: %-3d %-20s %-13s Создание: %-20s Последнее редактирование: %3s\n", tasks[i].Id, tasks[i].Description, tasks[i].Status, tasks[i].CreatedAt, tasks[i].UpdatedAt)
		}
		return
	}
	fmt.Printf("Вот список всех созданных вами задач со статусом %s\n", newStatus)
	for i := range tasks {
		if tasks[i].Status == newStatus {
			fmt.Printf(" ID: %-3d %-20s %-13s Создание: %-20s Последнее редактирование: %3s\n", tasks[i].Id, tasks[i].Description, tasks[i].Status, tasks[i].CreatedAt, tasks[i].UpdatedAt)
		}
	}
}
