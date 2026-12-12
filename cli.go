package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"sort"

	"github.com/urfave/cli/v2"
	"golang.org/x/oauth2"
)

var (
	version   = "unknown"
	buildDate = "unknown"
)

// parseCLI parses command lines arguments.
func parseCLI() error {
	log.SetOutput(os.Stdout)

	cli.VersionPrinter = func(c *cli.Context) {
		fmt.Fprintln(os.Stdout, "Version:\t", c.App.Version)
		fmt.Fprintln(os.Stdout, "Build Date:\t", buildDate)
	}

	if err := newApp().Run(os.Args); err != nil {
		return fmt.Errorf("failed to parse command line arguments: %w", err)
	}
	return nil
}

// credentialFlags returns the OAuth2 client flags. They are declared both on the
// application and on each command, so that they can be given on either side of the
// command name. Only the application ones read the environment, which keeps an
// explicit flag stronger than an environment variable.
func credentialFlags(fromEnv bool) []cli.Flag {
	id := &cli.StringFlag{
		Name:    "id",
		Aliases: []string{"i"},
		Usage:   "Google Drive API Client ID.",
	}
	secret := &cli.StringFlag{
		Name:    "secret",
		Aliases: []string{"s"},
		Usage:   "Google Drive API Client Secret.",
	}
	if fromEnv {
		id.EnvVars = []string{"EA_GDRIVE_CLIENT_ID"}
		secret.EnvVars = []string{"EA_GDRIVE_CLIENT_SECRET"}
	}
	return []cli.Flag{id, secret}
}

func newApp() *cli.App {
	cliapp := cli.NewApp()
	cliapp.Name = "gdrive"
	cliapp.Usage = "Tool for transferring easily files from or to google drive"
	cliapp.UsageText = "gdrive <command> [options]"
	cliapp.Description = "Build: " + buildDate
	cliapp.Version = version

	cliapp.Flags = credentialFlags(true)
	cliapp.CommandNotFound = func(c *cli.Context, command string) {
		fmt.Fprintf(os.Stderr, "Error. Unknown command: '%s'\n\n", command)
		cli.ShowAppHelpAndExit(c, 1)
	}

	flags := credentialFlags(false)
	cliapp.Commands = []*cli.Command{
		cmdAuth(flags),
		cmdRefresh(flags),
		cmdRevoke(flags),
		cmdList(flags),
		cmdPut(flags),
		cmdGet(flags),
		cmdDelete(flags),
		cmdRename(flags),
		cmdInfo(flags),
	}

	sort.Sort(cli.FlagsByName(cliapp.Flags))
	sort.Sort(cli.CommandsByName(cliapp.Commands))

	return cliapp
}

func cmdAuth(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "auth",
		Usage:     "Authorization process, need to be performed at list one time",
		UsageText: "gdrive auth",
		Action: withConfig(func(_ *cli.Context, conf *oauth2.Config) error {
			return authProcess(conf)
		}),
		Flags: flags,
	}
}

func cmdRefresh(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "refresh",
		Usage:     "Refresh authorization token if needed",
		UsageText: "gdrive refresh",
		Action: withConfig(func(_ *cli.Context, conf *oauth2.Config) error {
			tok, err := loadToken()
			if err != nil {
				return err
			}
			_, err = refreshToken(conf, tok)
			if err != nil {
				return err
			}
			return err
		}),
		Flags: flags,
	}
}

func cmdRevoke(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "revoke",
		Usage:     "Revoke authorization token",
		UsageText: "gdrive revoke",
		Action: withConfig(func(_ *cli.Context, conf *oauth2.Config) error {
			tok, err := loadToken()
			if err != nil {
				return err
			}
			err = revokeToken(conf, tok)
			if err != nil {
				return err
			}
			return err
		}),
		Flags: flags,
	}
}

func cmdList(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "list",
		Usage:     "Print list all available google drive files",
		UsageText: "gdrive list [-f, --filter=<filter>]",
		Action: withConfig(func(c *cli.Context, conf *oauth2.Config) error {
			return listFiles(conf, c.String("f"))
		}),
		Flags: append(flags,
			&cli.StringFlag{
				Name:    "filter",
				Aliases: []string{"f"},
				Value:   "",
				Hidden:  false,
			},
		),
	}
}

func cmdPut(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "put",
		Usage:     "Upload the given file to google drive, if ID is provided overwrite the file",
		UsageText: "gdrive put <filename> [<ID>]",
		Action: withConfig(func(c *cli.Context, conf *oauth2.Config) error {
			if c.Args().Get(0) == "" {
				fmt.Fprintln(os.Stderr, "filename must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return putFile(conf, c.Args().Get(0), c.Args().Get(1))
		}),
		Flags: flags,
	}
}

func cmdGet(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "get",
		Usage:     "Download the file with given ID to the given filename",
		UsageText: "gdrive get <ID> <filename>",
		Action: withConfig(func(c *cli.Context, conf *oauth2.Config) error {
			if c.Args().Len() == 0 {
				fmt.Fprintln(os.Stderr, "ID must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			if c.Args().Len() == 1 {
				fmt.Fprintln(os.Stderr, "filename must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return getFile(conf, c.Args().Get(0), c.Args().Get(1))
		}),
		Flags: flags,
	}
}

func cmdDelete(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Usage:     "Delete the file with given ID",
		UsageText: "gdrive delete <ID>",
		Action: withConfig(func(c *cli.Context, conf *oauth2.Config) error {
			if c.Args().Len() == 0 {
				fmt.Fprintln(os.Stderr, "ID must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return deleteFile(conf, c.Args().Get(0))
		}),
		Flags: flags,
	}
}

func cmdRename(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "rename",
		Usage:     "Rename the file with given ID with the given name",
		UsageText: "gdrive rename <ID> <name>",
		Action: withConfig(func(c *cli.Context, conf *oauth2.Config) error {
			if c.Args().Len() == 0 {
				fmt.Fprintln(os.Stderr, "ID must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			if c.Args().Len() == 1 {
				fmt.Fprintln(os.Stderr, "name must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return renameFile(conf, c.Args().Get(0), c.Args().Get(1))
		}),
		Flags: flags,
	}
}

func cmdInfo(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "info",
		Usage:     "Display the details for the file with the given ID",
		UsageText: "gdrive info <ID>",
		Action: withConfig(func(c *cli.Context, conf *oauth2.Config) error {
			if c.Args().Get(0) == "" {
				fmt.Fprintln(os.Stderr, "ID must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return infoFile(conf, c.Args().Get(0))
		}),
		Flags: flags,
	}
}

// withConfig adapts an action that needs the OAuth2 configuration.
func withConfig(action func(*cli.Context, *oauth2.Config) error) cli.ActionFunc {
	return func(c *cli.Context) error {
		conf, err := getConfig(c)
		if err != nil {
			return err
		}
		return action(c, conf)
	}
}

// lookupFlag returns the first non empty value of a flag, from the command up to the application.
func lookupFlag(c *cli.Context, name string) string {
	for _, ctx := range c.Lineage() {
		if value := ctx.String(name); value != "" {
			return value
		}
	}
	return ""
}

func getConfig(c *cli.Context) (*oauth2.Config, error) {
	id := lookupFlag(c, "id")
	secret := lookupFlag(c, "secret")
	if id == "" || secret == "" {
		return nil, errors.New("client ID and secret are required: use --id and --secret, " +
			"or set EA_GDRIVE_CLIENT_ID and EA_GDRIVE_CLIENT_SECRET")
	}

	conf := &oauth2.Config{
		ClientID:     id,
		ClientSecret: secret,
		RedirectURL:  "",
		Scopes: []string{
			"email",
			"profile",
			"https://www.googleapis.com/auth/drive.file",
		},
		Endpoint: Endpoint,
	}

	return conf, nil
}
