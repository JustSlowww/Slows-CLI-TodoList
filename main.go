package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/rivo/tview"
)

func initTasksList() error {
	appdata, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dataDir := filepath.Join(appdata, "JustTodo")
	err = os.MkdirAll(dataDir, 0o755)
	if err != nil {
		return err
	}
	tasks, err := readTasks()
	if err != nil {
		return err
	}
	var bytes []byte
	if tasks == nil {
		bytes, err = json.MarshalIndent(map[string]bool{}, "", "  ")
		if err != nil {
			return err
		}
	} else {
		bytes, err = json.MarshalIndent(tasks, "", "  ")
		if err != nil {
			return err
		}
	}
	err = os.WriteFile(filepath.Join(dataDir, "tasks.json"), bytes, 0600)
	if err != nil {
		return err
	}
	return nil
}
func readTasks() (map[string]bool, error) {
	tasks := make(map[string]bool)
	appdata, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dataDir := filepath.Join(appdata, "JustTodo", "tasks.json")
	file, err := os.ReadFile(dataDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	err = json.Unmarshal(file, &tasks)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}
func addNewTask(task string, tasks map[string]bool) error {
	if _, exists := tasks[task]; !exists {
		tasks[task] = false
	}
	appdata, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dataDir := filepath.Join(appdata, "JustTodo", "tasks.json")
	bytes, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(dataDir, bytes, 0600)
	if err != nil {
		return err
	}
	return nil
}
func deleteTask(task string, tasks map[string]bool) error {
	if _, exists := tasks[task]; exists {
		delete(tasks, task)
	}
	appdata, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dataDir := filepath.Join(appdata, "JustTodo", "tasks.json")
	bytes, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(dataDir, bytes, 0600)
	if err != nil {
		return err
	}
	return nil
}
func markAsDone(task string, tasks map[string]bool) error {
	if _, exists := tasks[task]; exists {
		tasks[task] = true
	}
	appdata, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dataDir := filepath.Join(appdata, "JustTodo", "tasks.json")
	bytes, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(dataDir, bytes, 0600)
	if err != nil {
		return err
	}
	return nil
}
func markAsUnDone(task string, tasks map[string]bool) error {
	if _, exists := tasks[task]; exists {
		tasks[task] = false
	}
	appdata, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dataDir := filepath.Join(appdata, "JustTodo", "tasks.json")
	bytes, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(dataDir, bytes, 0600)
	if err != nil {
		return err
	}
	return nil
}
func main() {
	var tasks map[string]bool
	err := initTasksList()
	if err != nil {
		log.Fatal(err)
		return
	}
	tasks, err = readTasks() // _ is tasks map
	if err != nil {
		log.Fatal(err)
		return
	}
	pages := tview.NewPages()
	form := tview.NewForm()
	pages.SetChangedFunc(func() {
		tasks, err = readTasks()
		if err != nil {
			log.Println(err)
			return
		}
	})
	form.SetBorder(true).SetTitle("JustSlows Todo Cli Tool").SetTitleAlign(tview.AlignCenter)
	for key, b := range tasks {
		form.AddCheckbox(key, b, func(checked bool) {
			switch checked {
			case true:
				err = markAsDone(key, tasks)
				if err != nil {
					log.Println(err)
					return
				}
			case false:
				err = markAsUnDone(key, tasks)
				if err != nil {
					log.Println(err)
					return
				}
			}
		})
	}
	form.AddButton("Add New Task", func() {
		pages.SwitchToPage("newTask")
	})
	var newTask *tview.Form
	newTask = tview.NewForm().
		AddInputField("Task name", "", 50, nil, nil).
		AddButton("Submit", func() {
			formVal := (newTask.GetFormItemByLabel("Task name")).(*tview.InputField).GetText()
			err = addNewTask(formVal, tasks)
			if err != nil {
				log.Println(err)
				return
			}
			form.AddCheckbox(formVal, false, func(checked bool) {
				switch checked {
				case true:
					err = markAsDone(formVal, tasks)
					if err != nil {
						log.Println(err)
						return
					}
				case false:
					err = markAsUnDone(formVal, tasks)
					if err != nil {
						log.Println(err)
						return
					}
				}
			})
			pages.SwitchToPage("form")
		})
	newTask.SetBorder(true).SetTitle("JustSlows Todo Cli Tool - New Task").SetTitleAlign(tview.AlignCenter)
	pages.AddPage("newTask", newTask, true, false)
	pages.AddPage("form", form, true, true)
	err = tview.NewApplication().SetRoot(pages, true).EnableMouse(true).Run()
	if err != nil {
		log.Fatal(err)
		return
	}
	tview.NewApplication()
}
