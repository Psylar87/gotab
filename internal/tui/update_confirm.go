package tui

func handleConfirmKeyDown(m *Model, key string) *Model {
	switch key {
	case "enter":
		if m.ConfirmAction != nil {
			err := m.ConfirmAction()
			if err != nil {
				m.ErrMsg = err.Error()
			} else {
				m.InfoMsg = "Operation completed"
			}

			if !m.ShouldQuit {
				m.ReloadJobs()
				m.CurrentView = ViewList
			}
		} else {
			m.CurrentView = ViewList
		}
	case "esc", "escape":
		m.CurrentView = ViewList
	}

	return m
}
