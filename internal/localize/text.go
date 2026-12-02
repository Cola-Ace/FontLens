package localize

import "fmt"

type Text struct {
	Chinese string
	English string
}

func (t Text) For(chinese bool) string {
	if chinese && t.Chinese != "" {
		return t.Chinese
	}
	return t.English
}

type translatedError struct{ Text }

func (e translatedError) Error() string { return e.English }

func Errorf(chinese, english string, args ...any) error {
	translated := make([]any, len(args))
	for i, value := range args {
		if err, ok := value.(error); ok {
			value = ErrorText(err, true)
		}
		translated[i] = value
	}
	return translatedError{Text{Chinese: fmt.Sprintf(chinese, translated...), English: fmt.Sprintf(english, args...)}}
}

func ErrorText(err error, chinese bool) string {
	if translated, ok := err.(translatedError); ok {
		return translated.For(chinese)
	}
	return err.Error()
}
