package functions

import (
	"errors"
	"strings"
)

var commands = map[string][]string{ //СОРТИРОВКА ПО ТЭГАМ ДЛЯ ВХОДЯЩИХ КОМАНД(ДЛЯ ВАРИАТИВНОСТИ СИНТАКСИСА)
	"ADD":    {"добавить", "создать", "добавь", "создай"},
	"DELETE": {"удалить", "удали"},
	"UPDATE": {"обнови", "обновить", "изменить", "измени"},
	"MARK":   {"отметь", "отметить"},
	"LIST":   {"список"},
	"HELP":   {"help", "помощь", "команды"},
	"EXIT":   {"exit", "выход", "выйти", "выйди"},
}

func CommandSplit(str string) (string, string, error) { //ОПРЕДЕЛЯЕТ ПЕРВОЕ СЛОВО(КОМАНДУ) ИЗ ВХОДЯЩЕЙ СТРОКИ КАК ТЭГ ИЗ МАПЫ, ВОЗРАЩАЕТ ОСТАВШУЮСЯ СТРОКУ, ПРОВЕРЯЕТ НА ПУСТОЕ ЗНАЧЕНИЕ
	fields := strings.Fields(str)
	if len(fields) == 0 {
		return "", "", errors.New("пустая команда")
	}
	action := strings.ToLower(fields[0])
	for key, value := range commands {
		for _, phrase := range value {
			if phrase == action {
				if key == "HELP" || key == "EXIT" { //КОМАНДЫ EXIT И HELP НЕ СОДЕРЖАТ В СЕБЕ АРГУМЕНТА, ПОЭТОМУ ВОЗРАЩАТЬ НИЧЕГО НЕ НУЖНО
					return key, "", nil
				}
				if len(fields) > 1 { //ПРОВЕРЯЕТ, ЧТОБЫ ПОМИМО КОМАНДЫ БЫЛ И АРГУМЕНТ
					str = strings.Join(fields[1:], " ") //ВЫРЕЗАЕТ ИЗ ВСЕЙ СТРОКИ ПЕРВОЕ СЛОВО(КОМАНДУ), ОСТАВЛЯЕТ ОСТАЛЬНОЕ
					return key, str, nil
				} else {
					return "", "", errors.New("отсутствует аргумент")
				}
			}
		}
	}
	return "", str, errors.New("команда не найдена")
}
