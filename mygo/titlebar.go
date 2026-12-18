package main

// darkTitleBar has GTK draw the title bar as its dark theme does.
const darkTitleBar = `headerbar, .titlebar {
	background: #282828;
	color: #ffffff;
	border-color: #0f0f0f;
	box-shadow: none;
}
headerbar windowcontrols > button, .titlebar windowcontrols > button { color: #ffffff; }
headerbar:backdrop, .titlebar:backdrop { background: #242424; color: rgba(255, 255, 255, 0.6); }
headerbar windowcontrols > button:backdrop, .titlebar windowcontrols > button:backdrop { color: rgba(255, 255, 255, 0.6); }`
