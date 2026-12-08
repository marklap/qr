package cmd

import (
	"io"

	"github.com/spf13/cobra"
)

// Streams are the process I/O handles, injected so the command is testable.
type Streams struct {
	In           io.Reader
	Out          io.Writer
	Err          io.Writer
	InIsTerminal bool
}

// NewRootCmd builds the qr command around the given streams.
func NewRootCmd(streams Streams) *cobra.Command {
	var (
		filePath   string
		outputPath string
		force      bool
	)

	command := &cobra.Command{
		Use:           "qr [text]",
		Short:         "Generate a QR code PNG from text, a file, or stdin",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			content, err := resolveInput(args, filePath, streams.In, streams.InIsTerminal)
			if err != nil {
				return err
			}
			data, err := renderPNG(content)
			if err != nil {
				return err
			}
			return writeFile(outputPath, data, force)
		},
	}
	command.SetOut(streams.Out)
	command.SetErr(streams.Err)
	command.Flags().StringVarP(&filePath, "file", "f", "", "read QR content from this file")
	command.Flags().StringVarP(&outputPath, "output", "o", "", "destination PNG path (required)")
	command.Flags().BoolVar(&force, "force", false, "overwrite the output file if it exists")
	_ = command.MarkFlagRequired("output")
	return command
}
