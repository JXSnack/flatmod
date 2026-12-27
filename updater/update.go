package updater

const URL = "https://raw.githubusercontent.com/JXSnack/flatmod/refs/heads/main/app.json"
const Current = 4
const Display = "1.0.1"

type Update struct {
	Latest  int    `json:"latest"`
	Message string `json:"message"`
}
