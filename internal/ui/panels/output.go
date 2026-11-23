package panels

import "charm.land/bubbles/v2/viewport"

func RenderOutput(output viewport.Model) string {
	return output.View()
}
