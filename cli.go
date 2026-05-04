package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/urfave/cli/v2"
	"golang.org/x/oauth2"
)

var (
	version    = "unknown"
	buildDate  = "unknown"
	currentdir = ""
)

// parseCLI parses command lines arguments.
func parseCLI() error {
	currentdir, _ = filepath.Abs(filepath.Dir(os.Args[0]))
	log.SetOutput(os.Stdout)

	cliapp := cli.NewApp()
	cliapp.Name = "gdrive"
	cliapp.Usage = "Tool for transferring easily files from or to google drive"
	cliapp.UsageText = "gdrive <command> [options]"
	cliapp.Description = "Build: " + buildDate
	cliapp.Version = version

	cliapp.Flags = []cli.Flag{
		&cli.StringFlag{
			Name:     "id, i",
			Usage:    "Google Drive API Client ID.",
			Required: true,
			EnvVars:  []string{"EA_GDRIVE_CLIENT_ID"},
		},
		&cli.StringFlag{
			Name:     "secret, s",
			Usage:    "Google Drive API Client Secret.",
			Required: true,
			EnvVars:  []string{"EA_GDRIVE_CLIENT_SECRET"},
		},
	}
	cliapp.CommandNotFound = func(c *cli.Context, command string) {
		fmt.Fprintf(os.Stderr, "Error. Unknown command: '%s'\n\n", command)
		cli.ShowAppHelpAndExit(c, 1)
	}

	cli.VersionPrinter = func(c *cli.Context) {
		fmt.Fprintln(os.Stdout, "Version:\t", c.App.Version)
		fmt.Fprintln(os.Stdout, "Build Date:\t", buildDate)
	}

	cliapp.Commands = []*cli.Command{
		cmdAuth(cliapp.Flags),
		cmdRefresh(cliapp.Flags),
		cmdRevoke(cliapp.Flags),
		cmdList(cliapp.Flags),
		cmdPut(cliapp.Flags),
		cmdGet(cliapp.Flags),
		cmdDelete(cliapp.Flags),
		cmdRename(cliapp.Flags),
		cmdInfo(cliapp.Flags),
	}

	sort.Sort(cli.FlagsByName(cliapp.Flags))
	sort.Sort(cli.CommandsByName(cliapp.Commands))

	if err := cliapp.Run(os.Args); err != nil {
		return fmt.Errorf("failed to parse command line arguments: %w", err)
	}
	return nil
}

func cmdAuth(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "auth",
		Usage:     "Authorization process, need to be performed at list one time",
		UsageText: "gdrive auth",
		Action: func(c *cli.Context) error {
			return authProcess(getConfig(c))
		},
		Flags: flags,
	}
}

func cmdRefresh(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "refresh",
		Usage:     "Refresh authorization token if needed",
		UsageText: "gdrive refresh",
		Action: func(c *cli.Context) error {
			tok, err := loadToken()
			if err != nil {
				return err
			}
			_, err = refreshToken(getConfig(c), tok)
			if err != nil {
				return err
			}
			return err
		},
		Flags: flags,
	}
}

func cmdRevoke(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "revoke",
		Usage:     "Revoke authorization token",
		UsageText: "gdrive revoke",
		Action: func(c *cli.Context) error {
			tok, err := loadToken()
			if err != nil {
				return err
			}
			err = revokeToken(getConfig(c), tok)
			if err != nil {
				return err
			}
			return err
		},
		Flags: flags,
	}
}

func cmdList(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "list",
		Usage:     "Print list all available google drive files",
		UsageText: "gdrive list [-f, --filter=<filter>]",
		Action: func(c *cli.Context) error {
			return listFiles(getConfig(c), c.String("f"))
		},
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
		Action: func(c *cli.Context) error {
			if c.Args().Get(0) == "" {
				fmt.Fprintln(os.Stderr, "filename must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return putFile(getConfig(c), c.Args().Get(0), c.Args().Get(1))
		},
		Flags: flags,
	}
}

func cmdGet(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "get",
		Usage:     "Download the file with given ID to the given filename",
		UsageText: "gdrive get <ID> <filename>",
		Action: func(c *cli.Context) error {
			if c.Args().Len() == 0 {
				fmt.Fprintln(os.Stderr, "ID must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			if c.Args().Len() == 1 {
				fmt.Fprintln(os.Stderr, "filename must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return getFile(getConfig(c), c.Args().Get(0), c.Args().Get(1))
		},
		Flags: flags,
	}
}

func cmdDelete(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Usage:     "Delete the file with given ID",
		UsageText: "gdrive delete <ID>",
		Action: func(c *cli.Context) error {
			if c.Args().Len() == 0 {
				fmt.Fprintln(os.Stderr, "ID must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return deleteFile(getConfig(c), c.Args().Get(0))
		},
		Flags: flags,
	}
}

func cmdRename(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "rename",
		Usage:     "Rename the file with given ID with the given name",
		UsageText: "gdrive rename <ID> <name>",
		Action: func(c *cli.Context) error {
			if c.Args().Len() == 0 {
				fmt.Fprintln(os.Stderr, "ID must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			if c.Args().Len() == 1 {
				fmt.Fprintln(os.Stderr, "name must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return renameFile(getConfig(c), c.Args().Get(0), c.Args().Get(1))
		},
		Flags: flags,
	}
}

func cmdInfo(flags []cli.Flag) *cli.Command {
	return &cli.Command{
		Name:      "info",
		Usage:     "Display the details for the file with the given ID",
		UsageText: "gdrive info <ID>",
		Action: func(c *cli.Context) error {
			if c.Args().Get(0) == "" {
				fmt.Fprintln(os.Stderr, "ID must be defined")
				cli.ShowCommandHelpAndExit(c, c.Command.Name, 1)
			}
			return infoFile(getConfig(c), c.Args().Get(0))
		},
		Flags: flags,
	}
}

func getConfig(ctx *cli.Context) *oauth2.Config {
	id := ctx.String("id")
	secret := ctx.String("secret")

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

	return conf
}
