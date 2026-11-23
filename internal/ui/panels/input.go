package panels

import "charm.land/bubbles/v2/textinput"

func RenderInput(input textinput.Model) string {
	return input.View()
}
