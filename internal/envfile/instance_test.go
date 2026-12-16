package envfile

import "testing"

func TestTelegramRoleStandby(t *testing.T) {
	t.Setenv("CHASE_TELEGRAM_ROLE", "standby")
	if TelegramRole() != "standby" {
		t.Fatal(TelegramRole())
	}
	t.Setenv("CHASE_TELEGRAM_ROLE", "")
	if TelegramRole() != "active" {
		t.Fatal(TelegramRole())
	}
}

func TestCurrentInstanceTermux(t *testing.T) {
	t.Setenv("TERMUX_VERSION", "0.118")
	t.Setenv("CHASE_PORTABLE_DIR", "")
	t.Setenv("CHASE_INSTANCE_NAME", "telefono")
	i := CurrentInstance()
	if i.Kind != "termux" || i.Name != "telefono" {
		t.Fatalf("%+v", i)
	}
	if i.Describe("es") == "" || i.Describe("en") == "" {
		t.Fatal("describe vacío")
	}
}
