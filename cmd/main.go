package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type Students struct {
	Name  string
	Age   int
	Class string
}

var name string
var age int
var class string

func main() {

	var rootCmd = &cobra.Command{
		Use:   "student-cli",
		Short: "Student Management CLI",
	}

	var addCmd = &cobra.Command{
		Use:   "add",
		Short: "Add a new student",
		Run: func(cmd *cobra.Command, args []string) {

			student := Students{
				Name:  name,
				Age:   age,
				Class: class,
			}

			fmt.Println("Student saved")
			fmt.Println("Name:", student.Name)
			fmt.Println("Age:", student.Age)
			fmt.Println("Class:", student.Class)
		},
	}

	addCmd.Flags().StringVar(&name, "name", "", "Name of the student")
	addCmd.Flags().IntVar(&age, "age", 0, "Age of the student")
	addCmd.Flags().StringVar(&class, "class", "", "Class of the student")

	rootCmd.AddCommand(addCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}
