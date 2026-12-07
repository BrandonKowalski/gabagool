package gabagool

import (
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

// MetadataItem represents a key-value pair for display in an info section.
type MetadataItem struct {
	Label string
	Value string
}

// Section type constants for DetailScreen.
const (
	SectionTypeSlideshow   = iota // Image slideshow with navigation dots
	SectionTypeInfo               // Key-value metadata list
	SectionTypeDescription        // Wrapped text paragraph
	SectionTypeImage              // Single static image
	SectionTypeDropdown           // Interactive dropdown selector
	SectionTypeTable              // Table with rows and optional headers
)

// Table grid style constants.
const (
	TableGridNone            = iota // No lines, just spacing
	TableGridRowDividers            // Horizontal lines between rows
	TableGridFull                   // Full grid (horizontal + vertical)
	TableGridAlternatingRows        // Alternating row background colors
)

// TableRow represents a single row of cells in a table section.
type TableRow struct {
	Cells []string
}

// DropdownOption represents a selectable option in a dropdown section.
type DropdownOption struct {
	Label string // Display text
	Value string // Application-specific value
}

// Section defines a content block in a DetailScreen.
type Section struct {
	Type            int                         // Section type (SectionTypeSlideshow, etc.)
	Title           string                      // Section header text
	ImagePaths      []string                    // Image paths for slideshow/image sections
	Metadata        []MetadataItem              // Key-value pairs for info sections
	Description     string                      // Text content for description sections
	MaxWidth        int32                       // Maximum image width (0 = auto)
	MaxHeight       int32                       // Maximum image height (0 = auto)
	Alignment       int                         // Image alignment (cast from constants.TextAlign)
	DropdownOptions []DropdownOption            // Options for dropdown sections
	DropdownID      string                      // Unique identifier for dropdown state
	DefaultIndex    int                         // Initially selected dropdown index
	OnChange        func(option DropdownOption) // Callback when dropdown selection changes
	TableHeaders    []string                    // Optional column headers for table sections
	TableRows       []TableRow                  // Row data for table sections
	TableGrid       int                         // Grid style constant (default: TableGridNone)
	ImageLoad       *ImageLoad
	LoadingText     string
}

// DetailScreenOptions configures the appearance and behavior of a DetailScreen.
type DetailScreenOptions struct {
	Sections            []Section               // Content sections to display
	TitleColor          sdl.Color               // Color for title text
	MetadataColor       sdl.Color               // Color for metadata labels and values
	DescriptionColor    sdl.Color               // Color for description text
	BackgroundColor     sdl.Color               // Screen background color
	AllowAction         bool                    // Enable action button
	ActionButton        constants.VirtualButton // Button for primary action
	ConfirmButton       constants.VirtualButton // Button to confirm and exit
	MaxImageHeight      int32                   // Default max image height
	MaxImageWidth       int32                   // Default max image width
	ShowScrollbar       bool                    // Display scrollbar when content overflows
	ShowThemeBackground bool                    // Render theme background image
	StatusBar           StatusBarOptions        // Status icons configuration
}

// DropdownSelection represents the selected option from a dropdown.
type DropdownSelection struct {
	ID     string
	Option DropdownOption
	Index  int
}

// DetailScreenResult represents the result of the DetailScreen component.
type DetailScreenResult struct {
	Action             DetailAction
	DropdownSelections []DropdownSelection
}

// DefaultInfoScreenOptions returns a DetailScreenOptions with sensible defaults.
func DefaultInfoScreenOptions() DetailScreenOptions {
	return DetailScreenOptions{
		Sections:         []Section{},
		TitleColor:       sdl.Color{R: 255, G: 255, B: 255, A: 255},
		MetadataColor:    sdl.Color{R: 220, G: 220, B: 220, A: 255},
		DescriptionColor: sdl.Color{R: 200, G: 200, B: 200, A: 255},
		BackgroundColor:  sdl.Color{R: 0, G: 0, B: 0, A: 255},
		ActionButton:     constants.VirtualButtonA,
		ConfirmButton:    constants.VirtualButtonA,
		ShowScrollbar:    true,
		AllowAction:      false,
	}
}

// NewSlideshowSection creates an image slideshow section with left/right navigation.
func NewSlideshowSection(title string, imagePaths []string, maxWidth, maxHeight int32) Section {
	return Section{
		Type:       SectionTypeSlideshow,
		Title:      title,
		ImagePaths: imagePaths,
		MaxWidth:   maxWidth,
		MaxHeight:  maxHeight,
	}
}

// NewInfoSection creates a metadata section with labeled key-value pairs.
func NewInfoSection(title string, metadata []MetadataItem) Section {
	return Section{
		Type:     SectionTypeInfo,
		Title:    title,
		Metadata: metadata,
	}
}

// NewDescriptionSection creates a text section with word-wrapped content.
func NewDescriptionSection(title string, description string) Section {
	return Section{
		Type:        SectionTypeDescription,
		Title:       title,
		Description: description,
	}
}

// NewImageSection creates a single image section with configurable alignment.
func NewImageSection(title string, imagePath string, maxWidth, maxHeight int32, alignment constants.TextAlign) Section {
	return Section{
		Type:       SectionTypeImage,
		Title:      title,
		ImagePaths: []string{imagePath},
		MaxWidth:   maxWidth,
		MaxHeight:  maxHeight,
		Alignment:  int(alignment),
	}
}

// NewDropdownSection creates an interactive dropdown with selectable options.
func NewDropdownSection(title string, id string, options []DropdownOption, defaultIndex int) Section {
	return Section{
		Type:            SectionTypeDropdown,
		Title:           title,
		DropdownID:      id,
		DropdownOptions: options,
		DefaultIndex:    defaultIndex,
	}
}

// NewTableSection creates a table section with optional headers and configurable grid style.
func NewTableSection(title string, headers []string, rows []TableRow, gridStyle int) Section {
	return Section{
		Type:         SectionTypeTable,
		Title:        title,
		TableHeaders: headers,
		TableRows:    rows,
		TableGrid:    gridStyle,
	}
}

// DetailScreen displays a scrollable detail screen with sections.
func DetailScreen(title string, options DetailScreenOptions, footerHelpItems []FooterHelpItem) (*DetailScreenResult, error) {
	s := NewDetailScreen(title, options, footerHelpItems)
	defer s.Close()
	return s.finish(Run(s))
}
