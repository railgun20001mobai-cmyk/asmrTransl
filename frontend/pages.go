package frontend

func pageView(a *App, page string) {
	switch page {
	case "workbench":
		workbenchPage(a)
	case "queue":
		queuePage(a)
	case "dictionary":
		dictionaryPage(a)
	case "models":
		modelsPage(a)
	case "tools":
		toolsPage(a)
	case "logs":
		logsPage(a)
	case "settings":
		settingsPage(a)
	case "about":
		aboutPage(a)
	}
}
