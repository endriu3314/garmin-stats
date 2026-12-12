package commands

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/support/fit"
)

// InspectFit decodes and summarizes Garmin FIT files.
type InspectFit struct {
	messages bool
}

func (*InspectFit) Name() string        { return "fit:inspect" }
func (*InspectFit) Description() string { return "Inspect Garmin FIT files" }

func (i *InspectFit) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&i.messages, "messages", false, "Dump every message in each file")
}

func (*InspectFit) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "FILE", Description: "FIT files to inspect", Required: true, Many: true},
	}
}

func (i *InspectFit) Run(ctx context.Context, c *console.Console) error {
	for _, path := range c.Args {
		if err := i.inspect(c, path); err != nil {
			return err
		}
	}
	return nil
}

func (i *InspectFit) inspect(c *console.Console, path string) error {
	r, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	defer r.Close()

	files, err := fit.Decode(r)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	for n, f := range files {
		if len(files) > 1 {
			c.Infof("%s (file %d of %d)", path, n+1, len(files))
		} else {
			c.Info(path)
		}
		i.describe(c, f)
	}

	return nil
}

func (i *InspectFit) describe(c *console.Console, f fit.File) {
	h := f.Header
	c.Linef("Protocol %d, profile %d.%d, data size %d bytes", h.ProtocolVersion, h.ProfileVersion/1000, h.ProfileVersion%1000, h.DataSize)

	a := fit.NewActivity(f)
	id := a.FileID
	product := strconv.Itoa(int(id.Product))
	if id.ProductName != "" {
		product += " (" + id.ProductName + ")"
	}
	c.Linef("File ID: type %d, manufacturer %d, product %s, created %s",
		id.Type, id.Manufacturer, product, id.TimeCreated.UTC().Format(time.RFC3339))

	rows := make([][]string, 0, len(a.Sessions))
	for _, s := range a.Sessions {
		rows = append(rows, []string{
			s.Sport.String(),
			s.StartTime.UTC().Format(time.RFC3339),
			s.ElapsedTime.Round(time.Second).String(),
			s.TimerTime.Round(time.Second).String(),
			fmt.Sprintf("%.2f", s.Distance/1000),
			strconv.Itoa(int(s.AvgHeartRate)),
			strconv.Itoa(int(s.MaxHeartRate)),
			fmt.Sprintf("%.1f", s.AvgSpeed*3.6),
			strconv.Itoa(int(s.TotalAscent)),
			strconv.Itoa(int(s.TotalDescent)),
			strconv.Itoa(int(s.Calories)),
		})
	}
	c.Table([]string{"Sport", "Start", "Elapsed", "Timer", "Dist (km)", "Avg HR", "Max HR", "Avg km/h", "Ascent (m)", "Descent (m)", "Calories"}, rows)
	c.Linef("%d laps, %d records", len(a.Laps), len(a.Records))

	counts := map[string]int{}
	for _, m := range f.Messages {
		counts[m.Name()]++
	}
	names := make([]string, 0, len(counts))
	for name := range counts {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int {
		if v := cmp.Compare(counts[b], counts[a]); v != 0 {
			return v
		}
		return cmp.Compare(a, b)
	})
	countRows := make([][]string, 0, len(names))
	for _, name := range names {
		countRows = append(countRows, []string{name, strconv.Itoa(counts[name])})
	}
	c.Table([]string{"Message", "Count"}, countRows)

	if i.messages {
		i.dumpMessages(c, f)
	}
}

func (i *InspectFit) dumpMessages(c *console.Console, f fit.File) {
	for idx, m := range f.Messages {
		var b strings.Builder
		fmt.Fprintf(&b, "[%d] %s", idx, m.Name())
		for _, field := range m.Fields {
			fmt.Fprintf(&b, " %d=%v", field.Num, field.Value)
		}
		for _, d := range m.DeveloperFields {
			name := d.Name
			if name == "" {
				name = fmt.Sprintf("dev_%d", d.Num)
			}
			fmt.Fprintf(&b, " %s=%v", name, d.Value)
		}
		c.Line(b.String())
	}
}
