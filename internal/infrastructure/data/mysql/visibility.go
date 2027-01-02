package mysql

const (
	visibilityPrivate uint8 = 1
	visibilityPublic  uint8 = 2
)

func parseVisibility(visibility uint8) string {
	switch visibility {
	case visibilityPrivate:
		return "PRIVATE"
	case visibilityPublic:
		return "PUBLIC"
	default:
		return ""
	}
}

func formatVisibility(visibility string) uint8 {
	switch visibility {
	case "PRIVATE":
		return visibilityPrivate
	case "PUBLIC":
		return visibilityPublic
	default:
		return 0
	}
}
