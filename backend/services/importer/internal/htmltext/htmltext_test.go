package htmltext

import "testing"

func TestToText(t *testing.T) {
	in := `<h2>Ноутбук эры&nbsp;ИИ</h2><p>Лёгкий корпус<br>и яркий экран.</p><ul><li>16 ГБ</li><li>1 ТБ</li></ul><script>x</script>`
	want := "Ноутбук эры ИИ\n\nЛёгкий корпус\nи яркий экран.\n\n• 16 ГБ\n• 1 ТБ"
	if got := ToText(in); got != want {
		t.Fatalf("ToText:\n%q\nwant\n%q", got, want)
	}
	if got := Truncate("один два три четыре", 10); got != "один два…" {
		t.Fatalf("Truncate = %q", got)
	}
}
