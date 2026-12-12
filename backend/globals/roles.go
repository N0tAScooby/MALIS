package globals_roles

// musn't change the lowercase strings after deployment as this is the only place they get declared
const (
	ADMIN            string = "admin"
	USER             string = "user"
	HAUSEL           string = "hausel"
	KLAMOTTENMEISTER string = "klamottenmeister"
)

var AllRoles = []string{ADMIN, USER, HAUSEL, KLAMOTTENMEISTER}
var AdminRoles = []string{ADMIN, HAUSEL}
var ClothesRoles = []string{KLAMOTTENMEISTER}
