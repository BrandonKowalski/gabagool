package main

import (
	"fmt"
	"strings"
	"time"

	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
)

func detailActionName(a gaba.DetailAction) string {
	switch a {
	case gaba.DetailActionNone:
		return "None"
	case gaba.DetailActionTriggered:
		return "Triggered"
	case gaba.DetailActionConfirmed:
		return "Confirmed"
	case gaba.DetailActionCancelled:
		return "Cancelled"
	}
	return fmt.Sprintf("Unknown (%d)", a)
}

func detailSummary(res *gaba.DetailScreenResult, err error) (string, error) {
	if err != nil {
		return "", err
	}
	lines := []string{"Action: " + detailActionName(res.Action)}
	if len(res.DropdownSelections) == 0 {
		lines = append(lines, "No dropdown selections")
	}
	for _, sel := range res.DropdownSelections {
		lines = append(lines, sel.ID+": "+sel.Option.Label)
	}
	return strings.Join(lines, "\n"), nil
}

func detailFooter() []gaba.FooterHelpItem {
	return []gaba.FooterHelpItem{
		{ButtonName: "B", HelpText: "Back"},
		{ButtonName: "A", HelpText: "Open / Confirm", IsConfirmButton: true},
	}
}

func tableRows() []gaba.TableRow {
	names := []string{"Super Mario World", "The Legend of Zelda: A Link to the Past", "Metroid", "Chrono Trigger", "Donkey Kong Country", "F-Zero"}
	years := []string{"1990", "1991", "1994", "1995", "1994", "1990"}
	sizes := []string{"512 KB", "1 MB", "3 MB", "4 MB", "4 MB", "512 KB"}
	rows := make([]gaba.TableRow, len(names))
	for i := range rows {
		rows[i] = gaba.TableRow{Cells: []string{names[i], years[i], sizes[i]}}
	}
	return rows
}

func allSections() []gaba.Section {
	headers := []string{"Title", "Year", "Size"}
	regions := []gaba.DropdownOption{
		{Label: "World", Value: "w"},
		{Label: "Europe", Value: "eu"},
		{Label: "Japan", Value: "jp"},
		{Label: "North America", Value: "na"},
	}
	versions := []gaba.DropdownOption{
		{Label: "Rev 0", Value: "0"},
		{Label: "Rev 1", Value: "1"},
		{Label: "Rev 2 (latest)", Value: "2"},
	}
	description := strings.Repeat("This description is long on purpose so it wraps across many lines and pushes the screen well past one page. ", 6) +
		"\n\nA second paragraph follows a blank line, and it should keep the same width and color as the first one."
	return []gaba.Section{
		gaba.NewSlideshowSection("Screenshots", []string{variantImage(0), variantImage(1), variantImage(2)}, 0, 0),
		gaba.NewInfoSection("Info", []gaba.MetadataItem{
			{Label: "Platform", Value: "Super Nintendo"},
			{Label: "Developer", Value: "A studio with a name long enough that it has to wrap onto another line"},
			{Label: "", Value: "An item with an empty label shows its value"},
			{Label: "Players", Value: "1 to 2"},
		}),
		gaba.NewDropdownSection("Region", "region", regions, 0),
		gaba.NewDropdownSection("Version", "version", versions, 2),
		gaba.NewImageSection("Cover, left", variantImage(3), 200, 120, constants.TextAlignLeft),
		gaba.NewImageSection("Cover, centered", variantImage(3), 200, 120, constants.TextAlignCenter),
		gaba.NewTableSection("Table, no grid", headers, tableRows(), gaba.TableGridNone),
		gaba.NewTableSection("Table, row dividers", headers, tableRows(), gaba.TableGridRowDividers),
		gaba.NewTableSection("Table, full grid", headers, tableRows(), gaba.TableGridFull),
		gaba.NewTableSection("Table, alternating rows", headers, tableRows(), gaba.TableGridAlternatingRows),
		gaba.NewDescriptionSection("Description", description),
	}
}

func loadingSections() []gaba.Section {
	cover := gaba.NewImageLoad()
	go func() {
		for i := 1; i <= 30; i++ {
			time.Sleep(100 * time.Millisecond)
			cover.SetProgress(float64(i) / 30)
		}
		cover.Ready(variantImage(3))
	}()
	broken := gaba.NewImageLoad()
	go func() {
		for i := 1; i <= 15; i++ {
			time.Sleep(100 * time.Millisecond)
			broken.SetProgress(float64(i) / 30)
		}
		broken.Fail()
	}()
	return []gaba.Section{
		gaba.NewInfoSection("Info", []gaba.MetadataItem{
			{Label: "Platform", Value: "Super Nintendo"},
			{Label: "Players", Value: "1 to 2"},
		}),
		gaba.NewLoadingImageSection("Cover", "Downloading", cover, 200, 120, constants.TextAlignCenter),
		gaba.NewLoadingImageSection("Fails halfway", "Downloading", broken, 200, 120, constants.TextAlignCenter),
		gaba.NewDescriptionSection("Description", "The cover shows a progress bar after half a second, then the image once it is ready. The second image fails halfway and its section disappears."),
	}
}

func detailScenarios() []scenario {
	return []scenario{
		{"Every section type", func() (string, error) {
			opts := gaba.DefaultInfoScreenOptions()
			opts.Sections = allSections()
			opts.StatusBar = gaba.StatusBarOptions{Enabled: true, ShowTime: true}
			return detailSummary(gaba.DetailScreen("A detail screen title that is too long to fit", opts, detailFooter()))
		}},
		{"Images loading in the background", func() (string, error) {
			opts := gaba.DefaultInfoScreenOptions()
			opts.Sections = loadingSections()
			return detailSummary(gaba.DetailScreen("Loading images", opts, detailFooter()))
		}},
		{"No sections", func() (string, error) {
			opts := gaba.DefaultInfoScreenOptions()
			return detailSummary(gaba.DetailScreen("Empty", opts, detailFooter()))
		}},
		{"Action on Y", func() (string, error) {
			opts := gaba.DefaultInfoScreenOptions()
			opts.Sections = []gaba.Section{
				gaba.NewDescriptionSection("Try it", "Y triggers the action. A or Start confirms. B goes back."),
				gaba.NewDropdownSection("Mode", "mode", []gaba.DropdownOption{{Label: "Fast", Value: "fast"}, {Label: "Safe", Value: "safe"}}, 1),
			}
			opts.AllowAction = true
			opts.ActionButton = constants.VirtualButtonY
			return detailSummary(gaba.DetailScreen("Action", opts, []gaba.FooterHelpItem{
				{ButtonName: "B", HelpText: "Back"},
				{ButtonName: "Y", HelpText: "Action"},
				{ButtonName: "A", HelpText: "Confirm", IsConfirmButton: true},
			}))
		}},
	}
}
