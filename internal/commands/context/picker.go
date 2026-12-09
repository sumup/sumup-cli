package context

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sumup/sumup-cli/internal/app"

	"github.com/sumup/sumup-cli/internal/display/message"
)

const debounceDelay = 500 * time.Millisecond

type membership struct {
	Resource membershipResource `json:"resource"`
}

type membershipResource struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Type       string         `json:"type"`
	Attributes map[string]any `json:"attributes"`
}

func listMemberships(ctx context.Context, client *app.Context, query url.Values) ([]membership, error) {
	if query == nil {
		query = make(url.Values)
	}
	query.Set("status", "accepted")
	var result struct {
		Items []membership `json:"items"`
	}
	if err := client.GetJSON(ctx, "/v0.1/memberships", query, &result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

func pickMerchant(ctx context.Context, client *app.Context, in io.Reader, out, statusOut io.Writer) (*membership, error) {
	memberships, err := listMemberships(ctx, client, nil)
	if err != nil {
		return nil, fmt.Errorf("list memberships: %w", err)
	}

	if len(memberships) == 0 {
		return nil, message.Warn(statusOut, "No memberships found.")
	}

	searchInput := textinput.New()
	searchInput.Placeholder = "Type to filter..."
	searchInput.CharLimit = 50

	p := tea.NewProgram(model{
		client:          client,
		ctx:             ctx,
		navigationStack: []navigationLevel{},
		currentLevel: navigationLevel{
			memberships: memberships,
		},
		displayed:   memberships,
		searchInput: searchInput,
	}, tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out))
	result, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("run interactive selection: %w", err)
	}
	resultModel := result.(model)
	if resultModel.err != nil {
		return nil, fmt.Errorf("search memberships: %w", resultModel.err)
	}
	if resultModel.selected == nil {
		return nil, message.Warn(statusOut, "No merchant selected.")
	}
	return resultModel.selected, nil
}

type searchResultMsg struct {
	requestID   int
	memberships []membership
	err         error
}

// searchDebounceMsg is sent after the debounce delay to trigger the actual search
type searchDebounceMsg struct{}

type navigationLevel struct {
	memberships []membership
	parentID    string
	parentType  string
	parentName  string
}

type model struct {
	ctx    context.Context
	client *app.Context
	// Error state
	err error
	// Stack of navigation levels for back navigation
	navigationStack []navigationLevel
	// Current level being displayed
	currentLevel navigationLevel
	// Currently displayed items (filtered or all)
	displayed []membership
	// Current cursor position in the list
	cursor int
	// Search input field
	searchInput textinput.Model
	// Whether search mode is active
	searching bool
	// Selected membership (if any)
	selected *membership
	// Whether a search is in progress
	loading bool
	// Last executed search query to avoid duplicate requests
	lastSearchQuery string
	// Whether a search is pending (debouncing)
	searchPending bool
	// Monotonic counter for searches so stale async responses can be ignored.
	nextSearchID int
	// Most recent in-flight search request.
	activeSearchID int
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

// clearSearch exits search mode and restores the current level's items
func (m *model) clearSearch() {
	m.searching = false
	m.searchInput.SetValue("")
	m.displayed = m.currentLevel.memberships
	m.lastSearchQuery = ""
	m.cursor = 0
	m.loading = false
	m.activeSearchID = 0
}

// pushLevel saves current level to stack and sets a new current level
func (m *model) pushLevel(newLevel navigationLevel) {
	m.navigationStack = append(m.navigationStack, m.currentLevel)
	m.currentLevel = newLevel
	m.displayed = newLevel.memberships
	m.cursor = 0
}

// popLevel returns to the previous navigation level
func (m *model) popLevel() {
	if len(m.navigationStack) == 0 {
		return
	}
	previousLevel := m.navigationStack[len(m.navigationStack)-1]
	m.navigationStack = m.navigationStack[:len(m.navigationStack)-1]
	m.currentLevel = previousLevel
	m.displayed = previousLevel.memberships
	m.cursor = 0
	m.loading = false
	m.activeSearchID = 0
}

// drillDownIntoOrg navigates into an organization to view its child merchants
func (m *model) drillDownIntoOrg(orgID, orgName string) tea.Cmd {
	parentType := "organization"
	newLevel := navigationLevel{
		memberships: []membership{},
		parentID:    orgID,
		parentType:  parentType,
		parentName:  orgName,
	}
	m.pushLevel(newLevel)
	m.loading = true
	return m.startMembershipSearch("", orgID, parentType)
}

// debounce returns a command that waits for the debounce delay before sending a searchDebounceMsg
func debounce() tea.Cmd {
	return tea.Tick(debounceDelay, func(t time.Time) tea.Msg {
		return searchDebounceMsg{}
	})
}

// searchMemberships performs an API call to search for memberships by name
func (m *model) startMembershipSearch(query string, parentID string, parentType string) tea.Cmd {
	m.nextSearchID++
	requestID := m.nextSearchID
	m.activeSearchID = requestID

	return m.searchMemberships(requestID, query, parentID, parentType)
}

func (m model) searchMemberships(requestID int, query string, parentID string, parentType string) tea.Cmd {
	return func() tea.Msg {
		queryValues := make(url.Values)
		if query != "" {
			queryValues.Set("resource.name", query)
		}
		if parentID != "" {
			queryValues.Set("resource.parent.id", parentID)
		}
		if parentType != "" {
			queryValues.Set("resource.parent.type", parentType)
		}
		memberships, err := listMemberships(m.ctx, m.client, queryValues)
		if err != nil {
			return searchResultMsg{requestID: requestID, err: err}
		}

		return searchResultMsg{requestID: requestID, memberships: memberships}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case searchResultMsg:
		if msg.requestID != m.activeSearchID {
			return m, nil
		}

		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.currentLevel.memberships = msg.memberships
		m.displayed = msg.memberships
		if m.cursor >= len(m.displayed) {
			m.cursor = max(0, len(m.displayed)-1)
		}
		return m, nil

	case searchDebounceMsg:
		if !m.searchPending {
			return m, nil
		}
		m.searchPending = false
		query := strings.TrimSpace(m.searchInput.Value())
		if query == m.lastSearchQuery {
			return m, nil
		}
		m.lastSearchQuery = query
		m.loading = true
		return m, m.startMembershipSearch(query, m.currentLevel.parentID, m.currentLevel.parentType)

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if !m.searching {
				return m, tea.Quit
			}
		case "esc":
			if m.searching {
				m.clearSearch()
			} else if len(m.navigationStack) > 0 {
				m.popLevel()
			}
			return m, nil
		case "/":
			if !m.searching {
				m.searching = true
				return m, m.searchInput.Focus()
			}
		case "enter":
			if m.searching {
				m.searching = false
				m.searchInput.Blur()
				return m, nil
			}
			if len(m.displayed) > 0 && m.cursor < len(m.displayed) {
				selectedMembership := m.displayed[m.cursor]
				if selectedMembership.Resource.Type == "organization" {
					return m, m.drillDownIntoOrg(selectedMembership.Resource.ID, selectedMembership.Resource.Name)
				} else {
					// Select merchant
					m.selected = &selectedMembership
					return m, tea.Quit
				}
			}
		case "up", "k":
			if !m.searching {
				if m.cursor > 0 {
					m.cursor--
				}
			}
		case "down", "j":
			if !m.searching {
				if m.cursor < len(m.displayed)-1 {
					m.cursor++
				}
			}
		}
	}

	if m.searching {
		oldValue := m.searchInput.Value()
		m.searchInput, cmd = m.searchInput.Update(msg)
		newValue := m.searchInput.Value()

		if oldValue != newValue {
			m.searchPending = true
			m.cursor = 0
			return m, tea.Batch(cmd, debounce())
		}
		return m, cmd
	}

	return m, nil
}

func (m model) View() tea.View {
	if m.err != nil {
		return tea.NewView(fmt.Sprintf("Error: %v\n", m.err))
	}

	var s strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))

	// Show title with breadcrumb if we're in an organization
	if m.currentLevel.parentName != "" {
		s.WriteString(titleStyle.Render(fmt.Sprintf("Select a merchant from: %s", m.currentLevel.parentName)))
	} else {
		s.WriteString(titleStyle.Render("Select a merchant or organization:"))
	}
	s.WriteString("\n\n")

	if m.searching {
		s.WriteString("Search: ")
		s.WriteString(m.searchInput.View())
		if m.loading {
			s.WriteString(" (loading...)")
		}
		s.WriteString("\n\n")
	}

	items := m.displayed
	maxVisible := 10
	start := 0
	end := len(items)

	if len(items) > maxVisible {
		if m.cursor >= maxVisible/2 {
			start = m.cursor - maxVisible/2
		}
		end = start + maxVisible
		if end > len(items) {
			end = len(items)
			start = max(0, end-maxVisible)
		}
	}

	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true)
	orgStyle := lipgloss.NewStyle().Faint(true)

	for i := start; i < end; i++ {
		membership := items[i]
		cursor := " "
		if i == m.cursor {
			cursor = ">"
		}

		var line string
		if membership.Resource.Type == "organization" {
			line = fmt.Sprintf("%s Organization: %s (%s)", cursor, membership.Resource.Name, membership.Resource.ID)
			if i != m.cursor {
				line = orgStyle.Render(line)
			}
		} else {
			// Get merchant code
			code := "-"
			if membership.Resource.Attributes != nil {
				if codeVal, ok := membership.Resource.Attributes["merchant_code"].(string); ok {
					code = codeVal
				}
			}
			line = fmt.Sprintf("%s %s (%s)", cursor, membership.Resource.Name, code)
		}

		if i == m.cursor {
			line = selectedStyle.Render(line)
		}
		s.WriteString(line)
		s.WriteString("\n")
	}

	if len(items) == 0 {
		if m.loading {
			s.WriteString("Loading...")
		} else {
			s.WriteString("No items found.")
		}
		s.WriteString("\n")
	} else if len(items) > maxVisible {
		fmt.Fprintf(&s, "\n(Showing %d-%d of %d)", start+1, end, len(items))
	}

	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	s.WriteString("\n\n")
	if m.searching {
		s.WriteString(helpStyle.Render("esc: exit search | enter: confirm | ctrl+c: quit"))
	} else {
		help := "↑/↓ or j/k: navigate | /: search | enter: select"
		if len(m.navigationStack) > 0 {
			help += " | esc: back"
		}
		help += " | ctrl+c/q: quit"
		s.WriteString(helpStyle.Render(help))
	}

	return tea.NewView(s.String())
}
