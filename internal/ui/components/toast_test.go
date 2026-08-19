package components

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestToastHostShowsTransientMessage(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	toast := NewToastHost(canvas.NewRectangle(color.Transparent))
	if toast.card.Visible() {
		t.Fatal("toast is visible before a message is shown")
	}

	toast.Show("Não foi possível excluir a empresa.", ToastError)
	if !toast.card.Visible() {
		t.Fatal("toast remains hidden after showing a message")
	}
	if toast.messageSegment.Text != "Não foi possível excluir a empresa." {
		t.Fatalf("toast message = %q", toast.messageSegment.Text)
	}
	if toast.background.StrokeWidth != 0 {
		t.Fatalf("toast border width = %v, want no border", toast.background.StrokeWidth)
	}
	if toast.messageSegment.Style.ColorName != theme.ColorNameForegroundOnPrimary {
		t.Fatalf("toast text color = %q, want white foreground", toast.messageSegment.Style.ColorName)
	}

	toast.Hide()
	if toast.card.Visible() {
		t.Fatal("toast remains visible after hiding")
	}
}

func TestToastHostCentersAlertInsideItsHost(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	toast := NewToastHost(canvas.NewRectangle(color.Transparent))
	toast.layer.Resize(fyne.NewSize(800, 600))
	toast.layer.layoutCard()

	wantX := (float32(800) - toast.card.Size().Width) / 2
	if got := toast.card.Position().X; got != wantX {
		t.Fatalf("toast x = %v, want centered position %v", got, wantX)
	}
	wantY := float32(600) - toastBottomOffset - toast.card.Size().Height
	if got := toast.card.Position().Y; got != wantY {
		t.Fatalf("toast y = %v, want bottom offset position %v", got, wantY)
	}
}

func TestToastHostUsesStrongSolidColor(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	toast := NewToastHost(canvas.NewRectangle(color.Transparent))
	toast.Show("Operação concluída.", ToastSuccess)

	want := color.NRGBA{R: 76, G: 175, B: 80, A: 255}
	if got := toast.background.FillColor; got != want {
		t.Fatalf("toast background = %v, want %v", got, want)
	}
}

func TestToastHostGrowsForWrappedMessage(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	toast := NewToastHost(canvas.NewRectangle(color.Transparent))
	toast.layer.Resize(fyne.NewSize(600, 400))
	toast.Show("Esta é uma mensagem longa para confirmar que o conteúdo continua legível quando o alerta precisa quebrar o texto em mais de uma linha.", ToastError)
	toast.layer.layoutCard()

	if got := toast.card.Size().Height; got <= toastMinimumHeight {
		t.Fatalf("toast height = %v, want height greater than one-line minimum", got)
	}
}

func TestToastHostRestartsEntryWhenShownDuringExit(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	toast := NewToastHost(canvas.NewRectangle(color.Transparent))
	toast.layer.Resize(fyne.NewSize(800, 600))
	toast.Show("Primeira mensagem", ToastInfo)
	toast.Hide()
	toast.Show("Mensagem atualizada", ToastSuccess)

	if !toast.card.Visible() {
		t.Fatal("toast was hidden by a stale exit animation")
	}
	if toast.messageSegment.Text != "Mensagem atualizada" {
		t.Fatalf("toast message = %q", toast.messageSegment.Text)
	}
}
