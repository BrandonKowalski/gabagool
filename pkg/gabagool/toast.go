package gabagool

import "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"

type ToastPosition = internal.ToastPosition

const (
	ToastBottom = internal.ToastBottom
	ToastTop    = internal.ToastTop
	ToastCenter = internal.ToastCenter
)

const DefaultToastDuration = internal.DefaultToastDuration

type ToastOptions = internal.ToastOptions

func ShowToast(message string, opts ToastOptions) {
	internal.ShowToast(message, opts)
}

func ClearToasts() {
	internal.ClearToasts()
}
