package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/melkeydev/go-blueprint/cmd/flags"
	"github.com/melkeydev/go-blueprint/cmd/program"
	"github.com/melkeydev/go-blueprint/cmd/steps"
	"github.com/melkeydev/go-blueprint/cmd/ui/multiInput"
	"github.com/melkeydev/go-blueprint/cmd/ui/multiSelect"
	"github.com/melkeydev/go-blueprint/cmd/ui/textinput"
	opentui "github.com/melkeydev/go-blueprint/cmd/ui"
	"github.com/melkeydev/go-blueprint/cmd/utils"
	"github.com/spf13/cobra"
)

const logo = `

 ____  _                       _       _   
|  _ \| |                     (_)     | |  
| |_) | |_   _  ___ _ __  _ __ _ _ __ | |_ 
|  _ <| | | | |/ _ \ '_ \| '__| | '_ \| __|
| |_) | | |_| |  __/ |_) | |  | | | | | |_ 
|____/|_|\__,_|\___| .__/|_|  |_|_| |_|\__|
				   | |                     
				   |_|                     

`

// Styles are now handled directly in the rendering code

func init() {
	var flagFramework flags.Framework
	var flagDBDriver flags.Database
	var advancedFeatures flags.AdvancedFeatures
	var flagGit flags.Git
	rootCmd.AddCommand(createCmd)

	createCmd.Flags().StringP("name", "n", "", "Name of project to create")
	createCmd.Flags().VarP(&flagFramework, "framework", "f", fmt.Sprintf("Framework to use. Allowed values: %s", strings.Join(flags.AllowedProjectTypes, ", ")))
	createCmd.Flags().VarP(&flagDBDriver, "driver", "d", fmt.Sprintf("Database drivers to use. Allowed values: %s", strings.Join(flags.AllowedDBDrivers, ", ")))
	createCmd.Flags().BoolP("advanced", "a", false, "Get prompts for advanced features")
	createCmd.Flags().Var(&advancedFeatures, "feature", fmt.Sprintf("Advanced feature to use. Allowed values: %s", strings.Join(flags.AllowedAdvancedFeatures, ", ")))
	createCmd.Flags().VarP(&flagGit, "git", "g", fmt.Sprintf("Git to use. Allowed values: %s", strings.Join(flags.AllowedGitsOptions, ", ")))

	utils.RegisterStaticCompletions(createCmd, "framework", flags.AllowedProjectTypes)
	utils.RegisterStaticCompletions(createCmd, "driver", flags.AllowedDBDrivers)
	utils.RegisterStaticCompletions(createCmd, "feature", flags.AllowedAdvancedFeatures)
	utils.RegisterStaticCompletions(createCmd, "git", flags.AllowedGitsOptions)
}

type Options struct {
	ProjectName *textinput.Output
	ProjectType *multiInput.Selection
	DBDriver    *multiInput.Selection
	Advanced    *multiSelect.Selection
	Workflow    *multiInput.Selection
	Git         *multiInput.Selection
}

// createCmd defines the "create" command for the CLI
var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a Go project and don't worry about the structure",
	Long:  "Go Blueprint is a CLI tool that allows you to focus on the actual Go code, and not the project structure. Perfect for someone new to the Go language",

	Run: func(cmd *cobra.Command, args []string) {
		var err error

		isInteractive := false
		flagName := cmd.Flag("name").Value.String()

		if flagName != "" && !utils.ValidateModuleName(flagName) {
			err = fmt.Errorf("'%s' is not a valid module name. Please choose a different name", flagName)
			log.Fatal(err)
		}

		rootDirName := utils.GetRootDir(flagName)
		if rootDirName != "" && doesDirectoryExistAndIsNotEmpty(rootDirName) {
			err = fmt.Errorf("directory '%s' already exists and is not empty. Please choose a different name", rootDirName)
			log.Fatal(err)
		}

		// VarP already validates the contents of the framework flag.
		// If this flag is filled, it is always valid
		flagFramework := flags.Framework(cmd.Flag("framework").Value.String())
		flagDBDriver := flags.Database(cmd.Flag("driver").Value.String())
		flagGit := flags.Git(cmd.Flag("git").Value.String())

		options := Options{
			ProjectName: &textinput.Output{},
			ProjectType: &multiInput.Selection{},
			DBDriver:    &multiInput.Selection{},
			Advanced: &multiSelect.Selection{
				Choices: make(map[string]bool),
			},
			Git: &multiInput.Selection{},
		}

		project := &program.Project{
			ProjectName:     flagName,
			ProjectType:     flagFramework,
			DBDriver:        flagDBDriver,
			FrameworkMap:    make(map[flags.Framework]program.Framework),
			DBDriverMap:     make(map[flags.Database]program.Driver),
			AdvancedOptions: make(map[string]bool),
			GitOptions:      flagGit,
		}

		steps := steps.InitSteps(flagFramework, flagDBDriver)
		fmt.Printf("%s\n", logo)

		// Create OpenTui renderer
		renderer := opentui.NewRenderer(120, 30)
		defer renderer.Close()

		// Setup terminal
		if err := renderer.SetupTerminal(false); err != nil {
			log.Fatal("Failed to setup terminal:", err)
		}

		// Advanced option steps:
		flagAdvanced, err := cmd.Flags().GetBool("advanced")
		if err != nil {
			log.Fatal("failed to retrieve advanced flag")
		}

		if flagAdvanced {
			fmt.Println("*** You are in advanced mode ***")
		}

			// Handle project name input
		if project.ProjectName == "" {
			isInteractive = true
			textInputModel := textinput.InitialTextInputModel(options.ProjectName, "What is the name of your project?", project)

			for {
				if err := textInputModel.View(renderer); err != nil {
					log.Fatal("Failed to render:", err)
				}

				// In a real implementation, you'd handle keyboard input here
				// For now, we'll simulate with a simple prompt
				fmt.Print("Enter project name: ")
				var input string
				if _, err := fmt.Scanln(&input); err != nil {
					log.Fatal("Failed to read input:", err)
				}
				options.ProjectName.Output = input

				if input != "" && !utils.ValidateModuleName(input) {
					fmt.Printf("'%s' is not a valid module name. Please choose a different name\n", input)
					continue
				}

				rootDirName = utils.GetRootDir(input)
				if doesDirectoryExistAndIsNotEmpty(rootDirName) {
					fmt.Printf("directory '%s' already exists and is not empty. Please choose a different name\n", rootDirName)
					continue
				}

				project.ProjectName = input
				if err := cmd.Flag("name").Value.Set(project.ProjectName); err != nil {
					log.Fatal("Failed to set name flag:", err)
				}
				break
			}
		}

		// Handle framework selection
		if project.ProjectType == "" {
			isInteractive = true
			step := steps.Steps["framework"]
			multiInputModel := multiInput.InitialModelMulti(step.Options, options.ProjectType, step.Headers, project)

			for {
				if err := multiInputModel.View(renderer); err != nil {
					log.Fatal("Failed to render:", err)
				}

				// Simulate selection - in real implementation, handle keyboard input
				fmt.Print("Select framework (enter number): ")
				var choice int
				if _, err := fmt.Scanln(&choice); err != nil {
					log.Fatal("Failed to read input:", err)
				}
				if choice >= 0 && choice < len(step.Options) {
					options.ProjectType.Choice = step.Options[choice].Title
					project.ProjectType = flags.Framework(strings.ToLower(options.ProjectType.Choice))
					if err := cmd.Flag("framework").Value.Set(project.ProjectType.String()); err != nil {
						log.Fatal("Failed to set framework flag:", err)
					}
					break
				}
			}
		}

		// Handle database driver selection
		if project.DBDriver == "" {
			isInteractive = true
			step := steps.Steps["driver"]
			multiInputModel := multiInput.InitialModelMulti(step.Options, options.DBDriver, step.Headers, project)

			for {
				if err := multiInputModel.View(renderer); err != nil {
					log.Fatal("Failed to render:", err)
				}

				// Simulate selection
				fmt.Print("Select database driver (enter number): ")
				var choice int
				if _, err := fmt.Scanln(&choice); err != nil {
					log.Fatal("Failed to read input:", err)
				}
				if choice >= 0 && choice < len(step.Options) {
					options.DBDriver.Choice = step.Options[choice].Title
					project.DBDriver = flags.Database(strings.ToLower(options.DBDriver.Choice))
					if err := cmd.Flag("driver").Value.Set(project.DBDriver.String()); err != nil {
						log.Fatal("Failed to set driver flag:", err)
					}
					break
				}
			}
		}

		// Handle advanced features
		if flagAdvanced {
			featureFlags := cmd.Flag("feature").Value.String()

			if featureFlags != "" {
				featuresFlagValues := strings.Split(featureFlags, ",")
				for _, key := range featuresFlagValues {
					project.AdvancedOptions[key] = true
				}
			} else {
				isInteractive = true
				// For now, skip advanced feature selection in this simplified version
				fmt.Println("Advanced features selection not implemented in this version")
			}
		}

		// Handle git options
		if project.GitOptions == "" {
			isInteractive = true
			step := steps.Steps["git"]
			multiInputModel := multiInput.InitialModelMulti(step.Options, options.Git, step.Headers, project)

			for {
				if err := multiInputModel.View(renderer); err != nil {
					log.Fatal("Failed to render:", err)
				}

				// Simulate selection
				fmt.Print("Select git option (enter number): ")
				var choice int
				if _, err := fmt.Scanln(&choice); err != nil {
					log.Fatal("Failed to read input:", err)
				}
				if choice >= 0 && choice < len(step.Options) {
					options.Git.Choice = step.Options[choice].Title
					project.GitOptions = flags.Git(strings.ToLower(options.Git.Choice))
					if err := cmd.Flag("git").Value.Set(project.GitOptions.String()); err != nil {
						log.Fatal("Failed to set git flag:", err)
					}
					break
				}
			}
		}

		currentWorkingDir, err := os.Getwd()
		if err != nil {
			log.Printf("could not get current working directory: %v", err)
			log.Fatal(err)
		}
		project.AbsolutePath = currentWorkingDir

		// Show spinner during project creation
		fmt.Println("Creating project...")

		// This calls the templates
		err = project.CreateMainFile()
		if err != nil {
			log.Printf("Problem creating files for project: %v", err)
			log.Fatal(err)
		}

		fmt.Println("\nNext steps:")
		fmt.Printf("• cd into the newly created project with: `cd %s`\n", utils.GetRootDir(project.ProjectName))

		if options.Advanced.Choices["React"] {
			options.Advanced.Choices["Htmx"] = false
			options.Advanced.Choices["Tailwind"] = false
			fmt.Println("• cd into frontend")
			fmt.Println("• npm install")
			fmt.Println("• npm run dev")
		}

		if options.Advanced.Choices["Tailwind"] {
			options.Advanced.Choices["Htmx"] = true
			fmt.Println("• Install the tailwind standalone cli if you haven't already, grab the executable for your platform from the latest release on GitHub")
			fmt.Println("• More info about the Tailwind CLI: https://tailwindcss.com/blog/standalone-cli")
		}

		if options.Advanced.Choices["Htmx"] {
			options.Advanced.Choices["react"] = false
			fmt.Println("• Install the templ cli if you haven't already by running `go install github.com/a-h/templ/cmd/templ@latest`")
			fmt.Println("• Generate templ function files by running `templ generate`")
		}

		if isInteractive {
			nonInteractiveCommand := utils.NonInteractiveCommand(cmd.Use, cmd.Flags())
			fmt.Println("Tip: Repeat the equivalent Blueprint with the following non-interactive command:")
			fmt.Printf("• %s\n", nonInteractiveCommand)
		}
	},
}

// doesDirectoryExistAndIsNotEmpty checks if the directory exists and is not empty
func doesDirectoryExistAndIsNotEmpty(name string) bool {
	if _, err := os.Stat(name); err == nil {
		dirEntries, err := os.ReadDir(name)
		if err != nil {
			log.Printf("could not read directory: %v", err)
			log.Fatal(err)
		}
		if len(dirEntries) > 0 {
			return true
		}
	}
	return false
}
