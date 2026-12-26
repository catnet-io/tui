package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type portChoice int

const (
	portsQuick portChoice = iota
	portsCommon
	portsCustom
	portChoices // number of choices
)

func (c portChoice) String() string {
	return [...]string{"Quick", "Common", "Custom"}[c]
}

type formField int

const (
	fieldTarget formField = iota
	fieldPorts
)

// form is the start screen: what to scan and which ports to test.
type form struct {
	field    formField
	target   textinput.Model
	choice   portChoice
	custom   textinput.Model
	networks []network
	err      string
}

func newForm() form {
	target := textinput.New()
	target.Prompt = ""
	target.Placeholder = "networks of this computer"
	custom := textinput.New()
	custom.Prompt = ""
	custom.Placeholder = "22,80,8000-8100"
	return form{target: target, custom: custom, networks: localNetworks()}
}

func (f *form) setTheme(t theme) {
	for _, in := range []*textinput.Model{&f.target, &f.custom} {
		setInputTheme(in, t)
	}
}

func setInputTheme(in *textinput.Model, t theme) {
	styles := in.Styles()
	styles.Focused.Text, styles.Blurred.Text = t.text, t.text
	styles.Focused.Placeholder, styles.Blurred.Placeholder = t.muted, t.muted
	styles.Cursor.Color = t.accent.GetForeground()
	in.SetStyles(styles)
}

// focus gives the keyboard to a field.
func (f *form) focus(field formField) tea.Cmd {
	f.field = field
	f.target.Blur()
	f.custom.Blur()
	switch {
	case field == fieldTarget:
		return f.target.Focus()
	case f.choice == portsCustom:
		return f.custom.Focus()
	}
	return nil
}

func (f form) ports() ([]int, error) {
	switch f.choice {
	case portsCommon:
		return commonPorts, nil
	case portsCustom:
		return parsePorts(f.custom.Value())
	}
	return quickPorts(), nil
}

func (f form) update(msg tea.Msg) (form, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		f.err = ""
		switch key.String() {
		case "tab", "shift+tab", "down", "up":
			return f, f.focus(fieldPorts - f.field)
		case "left", "right":
			// In the custom field the arrows move the cursor, until it reaches the start.
			editing := f.choice == portsCustom && (key.String() == "right" || f.custom.Position() > 0)
			if f.field != fieldPorts || editing {
				break
			}
			step := portChoice(1)
			if key.String() == "left" {
				step = portChoices - 1
			}
			f.choice = (f.choice + step) % portChoices
			return f, f.focus(fieldPorts)
		}
	}
	var targetCmd, customCmd tea.Cmd
	f.target, targetCmd = f.target.Update(msg)
	f.custom, customCmd = f.custom.Update(msg)
	return f, tea.Batch(targetCmd, customCmd)
}

func (f form) view(t theme, width int) []string {
	const indent = "  "
	inner := min(width-4, 72)
	f.target.SetWidth(inner - 3)
	f.custom.SetWidth(inner - 3)

	label := func(text string, field formField) string {
		if f.field == field {
			return indent + t.accent.Render(text)
		}
		return indent + t.strong.Render(text)
	}
	input := func(in textinput.Model, focused bool) string {
		bar := t.line
		if focused {
			bar = t.accent
		}
		return indent + bar.Render("▌") + " " + in.View()
	}
	note := func(text string) []string {
		var lines []string
		for _, line := range strings.Split(lipgloss.Wrap(text, inner, ""), "\n") {
			lines = append(lines, indent+t.muted.Render(line))
		}
		return lines
	}

	lines := []string{"", label("Target", fieldTarget), input(f.target, f.field == fieldTarget)}
	lines = append(lines, note(f.targetNote())...)
	lines = append(lines, "", label("Ports", fieldPorts))

	var choices []string
	for c := range portChoices {
		if c == f.choice {
			style := t.strong
			if f.field == fieldPorts {
				style = t.accent
			}
			choices = append(choices, style.Render("● "+c.String()))
		} else {
			choices = append(choices, t.muted.Render("○ "+c.String()))
		}
	}
	lines = append(lines, indent+strings.Join(choices, "   "))
	if f.choice == portsCustom {
		lines = append(lines, input(f.custom, f.field == fieldPorts))
	} else if ports, err := f.ports(); err == nil {
		lines = append(lines, note(joinPorts(ports))...)
	}

	lines = append(lines, "")
	return append(lines, note("Scan only networks you are authorized to test.")...)
}

func (f form) targetNote() string {
	const formats = "Address, CIDR or range (192.168.1.1-50), separated by commas."
	if len(f.networks) == 0 {
		return formats
	}
	const shown = 3
	var parts []string
	for _, n := range f.networks[:min(shown, len(f.networks))] {
		parts = append(parts, fmt.Sprintf("%s (%s)", n.cidr, count(n.addresses, "address", "addresses")))
	}
	if more := len(f.networks) - shown; more > 0 {
		parts = append(parts, fmt.Sprintf("%d more", more))
	}
	return formats + "\nEmpty scans " + strings.Join(parts, ", ") + "."
}
