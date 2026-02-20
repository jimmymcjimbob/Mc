package main

import (
“fmt”
“math/rand”
“os”
“sort”
“strconv”
“strings”
“time”

```
"github.com/NimbleMarkets/ntcharts/barchart"
"github.com/charmbracelet/bubbles/textinput"
tea "github.com/charmbracelet/bubbletea"
"github.com/charmbracelet/lipgloss"
```

)

// ––––– Styles –––––

var (
titleStyle = lipgloss.NewStyle().
Bold(true).
Foreground(lipgloss.Color(“205”)).
MarginBottom(1)

```
subtitleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("63"))

focusedStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("205"))

blurredStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

cursorStyle = focusedStyle

helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

errStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("196"))

tableHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")).
			Padding(0, 1)

tableCellStyle = lipgloss.NewStyle().
		Padding(0, 1)

tableAltCellStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Background(lipgloss.Color("236"))

buttonStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Padding(0, 3).
		MarginTop(1)

buttonFocusedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("205")).
			Padding(0, 3).
			MarginTop(1).
			Bold(true)

chartTitleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("229")).
		MarginBottom(1).
		MarginTop(1)

borderStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1, 2)
```

)

// ––––– Types –––––

type WeekEntry struct {
Week    int
Stories int
}

type ResultRow struct {
Weeks      int
Count      int
Percentage float64
Cumulative float64
}

type appState int

const (
stateInput appState = iota
stateRunning
stateResults
)

// Focus indices for input state
const (
focusStories = iota
focusIterations
focusWeek
focusStoriesCompleted
focusAddButton
focusGoButton
)

const totalFocusItems = 6

type model struct {
state appState

```
// Input fields
storiesInput    textinput.Model
iterationsInput textinput.Model
weekInput       textinput.Model
completedInput  textinput.Model
focusIndex      int

// Week data
weekData []WeekEntry

// Results
results    []ResultRow
scrollY    int
maxScrollY int

// Error message
errMsg string

// Terminal size
width  int
height int
```

}

type simulationDoneMsg struct {
results []ResultRow
}

// ––––– Simulation –––––

func runSimulation(stories, iterations int, weekData []WeekEntry) []ResultRow {
src := rand.NewSource(time.Now().UnixNano())
rng := rand.New(src)

```
freq := make(map[int]int)

for i := 0; i < iterations; i++ {
	remaining := stories
	weeks := 0
	for remaining > 0 {
		entry := weekData[rng.Intn(len(weekData))]
		remaining -= entry.Stories
		weeks++
	}
	freq[weeks]++
}

// Collect and sort keys
keys := make([]int, 0, len(freq))
for k := range freq {
	keys = append(keys, k)
}
sort.Ints(keys)

// Build result rows with cumulative percentage
results := make([]ResultRow, 0, len(keys))
cumulative := 0.0
for _, k := range keys {
	pct := float64(freq[k]) / float64(iterations) * 100.0
	cumulative += pct
	results = append(results, ResultRow{
		Weeks:      k,
		Count:      freq[k],
		Percentage: pct,
		Cumulative: cumulative,
	})
}

return results
```

}

func doSimulation(stories, iterations int, weekData []WeekEntry) tea.Cmd {
return func() tea.Msg {
results := runSimulation(stories, iterations, weekData)
return simulationDoneMsg{results: results}
}
}

// ––––– Model –––––

func newModel() model {
si := textinput.New()
si.Placeholder = “e.g. 20”
si.CharLimit = 6
si.Width = 20
si.Focus()
si.PromptStyle = focusedStyle
si.TextStyle = focusedStyle
si.Cursor.Style = cursorStyle

```
ii := textinput.New()
ii.Placeholder = "e.g. 10000"
ii.CharLimit = 8
ii.Width = 20

wi := textinput.New()
wi.Placeholder = "e.g. 1"
wi.CharLimit = 4
wi.Width = 10

ci := textinput.New()
ci.Placeholder = "e.g. 5"
ci.CharLimit = 6
ci.Width = 10

return model{
	state:           stateInput,
	storiesInput:    si,
	iterationsInput: ii,
	weekInput:       wi,
	completedInput:  ci,
	focusIndex:      focusStories,
	width:           100,
	height:          40,
}
```

}

func (m model) Init() tea.Cmd {
return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
switch msg := msg.(type) {
case tea.WindowSizeMsg:
m.width = msg.Width
m.height = msg.Height
return m, nil

```
case tea.KeyMsg:
	switch msg.String() {
	case "ctrl+c", "esc":
		if m.state == stateResults {
			// Go back to input
			m.state = stateInput
			m.results = nil
			m.scrollY = 0
			return m, nil
		}
		return m, tea.Quit

	case "q":
		if m.state == stateResults {
			return m, tea.Quit
		}
	}

	if m.state == stateInput {
		return m.updateInput(msg)
	}
	if m.state == stateResults {
		return m.updateResults(msg)
	}

case simulationDoneMsg:
	m.state = stateResults
	m.results = msg.results
	m.scrollY = 0
	return m, nil
}

// Pass to text inputs
if m.state == stateInput {
	return m.updateTextInputs(msg)
}
return m, nil
```

}

func (m model) updateTextInputs(msg tea.Msg) (tea.Model, tea.Cmd) {
var cmds []tea.Cmd

```
var cmd tea.Cmd
m.storiesInput, cmd = m.storiesInput.Update(msg)
cmds = append(cmds, cmd)

m.iterationsInput, cmd = m.iterationsInput.Update(msg)
cmds = append(cmds, cmd)

m.weekInput, cmd = m.weekInput.Update(msg)
cmds = append(cmds, cmd)

m.completedInput, cmd = m.completedInput.Update(msg)
cmds = append(cmds, cmd)

return m, tea.Batch(cmds...)
```

}

func (m model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
m.errMsg = “”

```
switch msg.String() {
case "tab", "shift+tab":
	dir := 1
	if msg.String() == "shift+tab" {
		dir = -1
	}
	m.focusIndex = (m.focusIndex + dir + totalFocusItems) % totalFocusItems
	m.updateFocus()
	return m, nil

case "up":
	if m.focusIndex > 0 {
		m.focusIndex--
		m.updateFocus()
	}
	return m, nil

case "down":
	if m.focusIndex < totalFocusItems-1 {
		m.focusIndex++
		m.updateFocus()
	}
	return m, nil

case "enter":
	if m.focusIndex == focusAddButton {
		return m.addWeekEntry()
	}
	if m.focusIndex == focusGoButton {
		return m.startSimulation()
	}
	// Move to next field on enter
	m.focusIndex = (m.focusIndex + 1) % totalFocusItems
	m.updateFocus()
	return m, nil

case "backspace", "delete":
	// Let the text input handle it
	return m.updateTextInputs(msg)

case "ctrl+d":
	// Delete last week entry
	if len(m.weekData) > 0 {
		m.weekData = m.weekData[:len(m.weekData)-1]
	}
	return m, nil
}

return m.updateTextInputs(msg)
```

}

func (m *model) updateFocus() {
inputs := []*textinput.Model{
&m.storiesInput,
&m.iterationsInput,
&m.weekInput,
&m.completedInput,
}
for i, inp := range inputs {
if i == m.focusIndex {
inp.Focus()
inp.PromptStyle = focusedStyle
inp.TextStyle = focusedStyle
inp.Cursor.Style = cursorStyle
} else {
inp.Blur()
inp.PromptStyle = blurredStyle
inp.TextStyle = blurredStyle
}
}
}

func (m model) addWeekEntry() (tea.Model, tea.Cmd) {
week, err := strconv.Atoi(strings.TrimSpace(m.weekInput.Value()))
if err != nil || week < 1 {
m.errMsg = “Invalid week number”
return m, nil
}
stories, err := strconv.Atoi(strings.TrimSpace(m.completedInput.Value()))
if err != nil || stories < 0 {
m.errMsg = “Invalid stories completed value”
return m, nil
}
m.weekData = append(m.weekData, WeekEntry{Week: week, Stories: stories})
m.weekInput.SetValue(””)
m.completedInput.SetValue(””)
m.focusIndex = focusWeek
m.updateFocus()
return m, nil
}

func (m model) startSimulation() (tea.Model, tea.Cmd) {
stories, err := strconv.Atoi(strings.TrimSpace(m.storiesInput.Value()))
if err != nil || stories < 1 {
m.errMsg = “Stories to estimate must be a positive number”
return m, nil
}
iterations, err := strconv.Atoi(strings.TrimSpace(m.iterationsInput.Value()))
if err != nil || iterations < 1 {
m.errMsg = “Iterations must be a positive number”
return m, nil
}
if len(m.weekData) == 0 {
m.errMsg = “Add at least one week of historical data”
return m, nil
}

```
m.state = stateRunning
return m, doSimulation(stories, iterations, m.weekData)
```

}

func (m model) updateResults(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
switch msg.String() {
case “up”, “k”:
if m.scrollY > 0 {
m.scrollY–
}
case “down”, “j”:
m.scrollY++
case “home”:
m.scrollY = 0
}
return m, nil
}

// ––––– View –––––

func (m model) View() string {
switch m.state {
case stateInput:
return m.viewInput()
case stateRunning:
return m.viewRunning()
case stateResults:
return m.viewResults()
}
return “”
}

func (m model) viewInput() string {
var b strings.Builder

```
b.WriteString(titleStyle.Render("🎲 Monte Carlo Story Estimator"))
b.WriteString("\n\n")

// Stories input
label := blurredStyle.Render("Stories to Estimate:")
if m.focusIndex == focusStories {
	label = focusedStyle.Render("Stories to Estimate:")
}
b.WriteString(label + "\n")
b.WriteString(m.storiesInput.View() + "\n\n")

// Iterations input
label = blurredStyle.Render("Number of Iterations:")
if m.focusIndex == focusIterations {
	label = focusedStyle.Render("Number of Iterations:")
}
b.WriteString(label + "\n")
b.WriteString(m.iterationsInput.View() + "\n\n")

// Week data section
b.WriteString(subtitleStyle.Render("Historical Week Data"))
b.WriteString("\n\n")

// Week data entry
weekLabel := blurredStyle.Render("Week #:")
if m.focusIndex == focusWeek {
	weekLabel = focusedStyle.Render("Week #:")
}
compLabel := blurredStyle.Render("Stories Completed:")
if m.focusIndex == focusStoriesCompleted {
	compLabel = focusedStyle.Render("Stories Completed:")
}

row := weekLabel + " " + m.weekInput.View() + "   " + compLabel + " " + m.completedInput.View()
b.WriteString(row + "\n\n")

// Add button
if m.focusIndex == focusAddButton {
	b.WriteString(buttonFocusedStyle.Render("[ Add Week ]"))
} else {
	b.WriteString(buttonStyle.Render("[ Add Week ]"))
}
b.WriteString("  ")

// Go button
if m.focusIndex == focusGoButton {
	b.WriteString(buttonFocusedStyle.Render("[ GO! ]"))
} else {
	b.WriteString(buttonStyle.Render("[ GO! ]"))
}
b.WriteString("\n\n")

// Error message
if m.errMsg != "" {
	b.WriteString(errStyle.Render("⚠ " + m.errMsg))
	b.WriteString("\n\n")
}

// Week data table
if len(m.weekData) > 0 {
	b.WriteString(m.renderWeekTable())
	b.WriteString("\n")
}

// Help
b.WriteString(helpStyle.Render("tab/shift+tab: navigate • enter: select • ctrl+d: delete last entry • esc: quit"))

return lipgloss.NewStyle().Padding(1, 2).Render(b.String())
```

}

func (m model) renderWeekTable() string {
var b strings.Builder

```
h1 := tableHeaderStyle.Render("Week")
h2 := tableHeaderStyle.Render("Stories")
b.WriteString(h1 + h2 + "\n")

for i, entry := range m.weekData {
	style := tableCellStyle
	if i%2 == 1 {
		style = tableAltCellStyle
	}
	c1 := style.Width(8).Render(fmt.Sprintf("%d", entry.Week))
	c2 := style.Width(10).Render(fmt.Sprintf("%d", entry.Stories))
	b.WriteString(c1 + c2 + "\n")
}

return b.String()
```

}

func (m model) viewRunning() string {
return lipgloss.NewStyle().Padding(1, 2).Render(
titleStyle.Render(“🎲 Monte Carlo Story Estimator”) + “\n\n” +
“Running simulation…”,
)
}

func (m model) viewResults() string {
var b strings.Builder

```
b.WriteString(titleStyle.Render("🎲 Monte Carlo Simulation Results"))
b.WriteString("\n\n")

// Results table
b.WriteString(subtitleStyle.Render("Forecast Distribution"))
b.WriteString("\n\n")
b.WriteString(m.renderResultsTable())
b.WriteString("\n")

// Percentage bar chart
chartWidth := m.width - 8
if chartWidth < 40 {
	chartWidth = 40
}
if chartWidth > 100 {
	chartWidth = 100
}
chartHeight := 12

b.WriteString(chartTitleStyle.Render("Percentage of Total (per week count)"))
b.WriteString("\n")
b.WriteString(m.renderPercentageChart(chartWidth, chartHeight))
b.WriteString("\n\n")

// Cumulative bar chart
b.WriteString(chartTitleStyle.Render("Cumulative Percentage"))
b.WriteString("\n")
b.WriteString(m.renderCumulativeChart(chartWidth, chartHeight))
b.WriteString("\n\n")

b.WriteString(helpStyle.Render("↑/↓: scroll • esc: back to input • q: quit"))

content := lipgloss.NewStyle().Padding(1, 2).Render(b.String())

// Simple scrolling: split into lines and take a window
lines := strings.Split(content, "\n")
viewHeight := m.height - 2
if viewHeight < 10 {
	viewHeight = 10
}

m.maxScrollY = len(lines) - viewHeight
if m.maxScrollY < 0 {
	m.maxScrollY = 0
}
scrollY := m.scrollY
if scrollY > m.maxScrollY {
	scrollY = m.maxScrollY
}

end := scrollY + viewHeight
if end > len(lines) {
	end = len(lines)
}

return strings.Join(lines[scrollY:end], "\n")
```

}

func (m model) renderResultsTable() string {
var b strings.Builder

```
h1 := tableHeaderStyle.Width(10).Render("Weeks")
h2 := tableHeaderStyle.Width(10).Render("Count")
h3 := tableHeaderStyle.Width(12).Render("Pct %")
h4 := tableHeaderStyle.Width(12).Render("Cum %")
b.WriteString(h1 + h2 + h3 + h4 + "\n")

for i, r := range m.results {
	style := tableCellStyle
	if i%2 == 1 {
		style = tableAltCellStyle
	}
	c1 := style.Width(10).Render(fmt.Sprintf("%d", r.Weeks))
	c2 := style.Width(10).Render(fmt.Sprintf("%d", r.Count))
	c3 := style.Width(12).Render(fmt.Sprintf("%.2f%%", r.Percentage))
	c4 := style.Width(12).Render(fmt.Sprintf("%.2f%%", r.Cumulative))
	b.WriteString(c1 + c2 + c3 + c4 + "\n")
}

return b.String()
```

}

func (m model) renderPercentageChart(w, h int) string {
bc := barchart.New(w, h)

```
barColor := lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

data := make([]barchart.BarData, 0, len(m.results))
for _, r := range m.results {
	data = append(data, barchart.BarData{
		Label: fmt.Sprintf("%d", r.Weeks),
		Values: []barchart.BarValue{
			{Name: "pct", Value: r.Percentage, Style: barColor},
		},
	})
}

bc.PushAll(data)
bc.Draw()
return bc.View()
```

}

func (m model) renderCumulativeChart(w, h int) string {
bc := barchart.New(w, h)

```
data := make([]barchart.BarData, 0, len(m.results))
for _, r := range m.results {
	// Color gradient: green for higher cumulative values
	color := lipgloss.Color("10") // green
	if r.Cumulative < 50 {
		color = lipgloss.Color("9") // red
	} else if r.Cumulative < 85 {
		color = lipgloss.Color("11") // yellow
	}

	data = append(data, barchart.BarData{
		Label: fmt.Sprintf("%d", r.Weeks),
		Values: []barchart.BarValue{
			{Name: "cum", Value: r.Cumulative, Style: lipgloss.NewStyle().Foreground(color)},
		},
	})
}

bc.PushAll(data)
bc.Draw()
return bc.View()
```

}

// ––––– Main –––––

func main() {
p := tea.NewProgram(newModel(), tea.WithAltScreen())
if _, err := p.Run(); err != nil {
fmt.Fprintf(os.Stderr, “Error: %v\n”, err)
os.Exit(1)
}
}
