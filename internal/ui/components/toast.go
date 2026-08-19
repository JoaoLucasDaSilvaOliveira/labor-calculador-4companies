package components

import (
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ToastKind controls the contextual appearance of the alert.
type ToastKind uint8

const (
	ToastInfo ToastKind = iota
	ToastSuccess
	ToastError
)

// ToastPresenter is the feedback contract consumed by pages. The concrete
// ToastHost can live outside the page being displayed, allowing feedback to
// survive workspace navigation.
type ToastPresenter interface {
	Show(text string, kind ToastKind)
	Hide()
}

const (
	toastDuration                  = 4 * time.Second
	toastAnimationDuration         = 450 * time.Millisecond
	toastBottomOffset      float32 = 24
	toastAnimationDistance float32 = 96
	toastHorizontalMargin  float32 = 24
	toastMinimumWidth      float32 = 380
	toastMinimumHeight     float32 = 56
)

// ToastHost overlays a centered, rounded Vuetify-like alert on a page. The
// alert rests 24px above the bottom of this host and enters/exits vertically,
// matching the intent of Animate.css backInUp and backOutDown.
type ToastHost struct {
	view           *fyne.Container
	layer          *toastOverlay
	card           *fyne.Container
	background     *canvas.Rectangle
	icon           *widget.Icon
	message        *widget.RichText
	messageSegment *widget.TextSegment

	mu         sync.Mutex
	timer      *time.Timer
	generation uint64
}

// NewToastHost overlays a toast layer on top of content. The host's width is
// the positioning context, so the alert is centered in the workspace rather
// than aligned to the application window or the sidebar.
func NewToastHost(content fyne.CanvasObject) *ToastHost {
	background := canvas.NewRectangle(toastBackground(ToastInfo))
	background.CornerRadius = 8
	background.StrokeColor = color.Transparent
	background.StrokeWidth = 0
	background.SetMinSize(fyne.NewSize(toastMinimumWidth, toastMinimumHeight))

	icon := widget.NewIcon(toastIcon(ToastInfo))
	messageSegment := &widget.TextSegment{
		Style: widget.RichTextStyle{
			Alignment: fyne.TextAlignLeading,
			ColorName: theme.ColorNameForegroundOnPrimary,
			Inline:    true,
		},
	}
	message := widget.NewRichText(messageSegment)
	message.Wrapping = fyne.TextWrapWord

	messageRow := container.NewBorder(
		nil,
		nil,
		container.NewPadded(icon),
		nil,
		message,
	)
	card := container.NewStack(background, container.NewPadded(messageRow))
	card.Hide()

	layer := newToastOverlay(card)
	return &ToastHost{
		view:           container.NewStack(content, layer),
		layer:          layer,
		card:           card,
		background:     background,
		icon:           icon,
		message:        message,
		messageSegment: messageSegment,
	}
}

// View returns the original page with the centered alert overlay mounted
// above it.
func (toast *ToastHost) View() fyne.CanvasObject {
	if toast == nil {
		return nil
	}
	return toast.view
}

// Show displays a transient alert and resets its timeout.
func (toast *ToastHost) Show(text string, kind ToastKind) {
	if toast == nil {
		return
	}

	toast.mu.Lock()
	toast.generation++
	generation := toast.generation
	if toast.timer != nil {
		toast.timer.Stop()
	}
	toast.background.FillColor = toastBackground(kind)
	toast.background.StrokeColor = color.Transparent
	toast.background.StrokeWidth = 0
	toast.background.Refresh()
	toast.icon.SetResource(toastIcon(kind))
	toast.messageSegment.Text = text
	toast.message.Refresh()
	toast.layer.ShowAnimated()
	toast.card.Refresh()
	toast.timer = time.AfterFunc(toastDuration, func() {
		hide := func() {
			toast.mu.Lock()
			defer toast.mu.Unlock()
			if generation != toast.generation {
				return
			}
			toast.layer.HideAnimated()
		}
		if fyne.CurrentApp() == nil {
			hide()
			return
		}
		fyne.Do(hide)
	})
	toast.mu.Unlock()
}

// Hide removes the current alert using the backOutDown exit animation.
func (toast *ToastHost) Hide() {
	if toast == nil {
		return
	}

	toast.mu.Lock()
	defer toast.mu.Unlock()
	toast.generation++
	if toast.timer != nil {
		toast.timer.Stop()
		toast.timer = nil
	}
	toast.layer.HideAnimated()
}

// toastOverlay owns the absolute position required for a centered snackbar.
// A regular Border/HBox would anchor it to the right and would also make the
// animation fight the layout engine.
type toastOverlay struct {
	widget.BaseWidget
	card             *fyne.Container
	animation        *fyne.Animation
	animationVersion uint64
}

func newToastOverlay(card *fyne.Container) *toastOverlay {
	layer := &toastOverlay{card: card}
	layer.ExtendBaseWidget(layer)
	return layer
}

func (layer *toastOverlay) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout(layer.card))
}

func (layer *toastOverlay) Resize(size fyne.Size) {
	layer.BaseWidget.Resize(size)
	layer.layoutCard()
}

// layoutCard centers the alert in the host and keeps its bottom edge at the
// fixed toastBottomOffset so ToastHost can re-layout after a message changes
// its height.
func (layer *toastOverlay) layoutCard() {
	if layer.Size().Width <= 0 || layer.Size().Height <= 0 {
		return
	}

	cardSize := layer.card.MinSize()
	maxWidth := layer.Size().Width - 2*toastHorizontalMargin
	if maxWidth < toastMinimumWidth {
		maxWidth = toastMinimumWidth
	}
	if cardSize.Width > maxWidth {
		cardSize.Width = maxWidth
	}
	layer.card.Resize(cardSize)
	layer.card.Move(layer.targetPosition())
}

func (layer *toastOverlay) targetPosition() fyne.Position {
	return fyne.NewPos(
		(layer.Size().Width-layer.card.Size().Width)/2,
		layer.Size().Height-toastBottomOffset-layer.card.Size().Height,
	)
}

func (layer *toastOverlay) hiddenPosition() fyne.Position {
	position := layer.targetPosition()
	position.Y = layer.Size().Height + toastAnimationDistance
	return position
}

func (layer *toastOverlay) stopAnimation() {
	layer.animationVersion++
	if layer.animation == nil {
		return
	}
	if fyne.CurrentApp() != nil {
		layer.animation.Stop()
	}
	layer.animation = nil
}

func (layer *toastOverlay) ShowAnimated() {
	layer.stopAnimation()
	wasVisible := layer.card.Visible()
	start := layer.card.Position()
	layer.layoutCard()
	target := layer.targetPosition()
	if !wasVisible {
		start = layer.hiddenPosition()
	}
	if wasVisible && start == target {
		layer.card.Move(target)
		layer.card.Show()
		return
	}
	if fyne.CurrentApp() == nil {
		layer.card.Move(target)
		layer.card.Show()
		return
	}

	layer.card.Move(start)
	layer.card.Show()
	version := layer.animationVersion
	layer.animation = fyne.NewAnimation(toastAnimationDuration, func(progress float32) {
		if version != layer.animationVersion {
			return
		}
		progress = backInUpProgress(progress)
		layer.card.Move(interpolatePosition(start, target, progress))
		if progress >= 1 {
			layer.card.Move(target)
			layer.animation = nil
		}
	})
	layer.animation.Start()
}

func (layer *toastOverlay) HideAnimated() {
	if !layer.card.Visible() {
		return
	}
	layer.stopAnimation()
	start := layer.card.Position()
	target := layer.hiddenPosition()
	if fyne.CurrentApp() == nil {
		layer.card.Move(target)
		layer.card.Hide()
		return
	}

	version := layer.animationVersion
	layer.animation = fyne.NewAnimation(toastAnimationDuration, func(progress float32) {
		if version != layer.animationVersion {
			return
		}
		progress = backOutDownProgress(progress)
		layer.card.Move(interpolatePosition(start, target, progress))
		if progress >= 1 {
			layer.card.Hide()
			layer.animation = nil
		}
	})
	layer.animation.Start()
}

func interpolatePosition(start, target fyne.Position, progress float32) fyne.Position {
	return fyne.NewPos(
		start.X+(target.X-start.X)*progress,
		start.Y+(target.Y-start.Y)*progress,
	)
}

// backInUpProgress follows Animate.css's backInUp structure: the element
// travels from below during the first 80% and settles into its final position
// during the remaining 20%.
func backInUpProgress(progress float32) float32 {
	if progress >= 0.8 {
		return 1
	}
	return progress / 0.8
}

// backOutDownProgress follows Animate.css's backOutDown structure: the alert
// remains settled for the first 20%, then exits below its host.
func backOutDownProgress(progress float32) float32 {
	if progress <= 0.2 {
		return 0
	}
	return (progress - 0.2) / 0.8
}

func toastBackground(kind ToastKind) color.Color {
	switch kind {
	case ToastSuccess:
		return color.NRGBA{R: 76, G: 175, B: 80, A: 255}
	case ToastError:
		return color.NRGBA{R: 211, G: 47, B: 47, A: 255}
	default:
		return color.NRGBA{R: 33, G: 150, B: 243, A: 255}
	}
}

func toastIcon(kind ToastKind) fyne.Resource {
	var icon fyne.Resource
	switch kind {
	case ToastSuccess:
		icon = theme.ConfirmIcon()
	case ToastError:
		icon = theme.ErrorIcon()
	default:
		icon = theme.InfoIcon()
	}
	return theme.NewColoredResource(icon, theme.ColorNameForegroundOnPrimary)
}
