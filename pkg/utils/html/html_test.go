package html_utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStripHTML(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{
			name: "simple tags",
			html: `<p>Hello <b>world</b>!</p>`,
			want: "Hello world !",
		},
		{
			name: "nested tags",
			html: `<div><p>Hello <strong>world</strong></p></div>`,
			want: "Hello world",
		},
		{
			name: "links",
			html: `<p>Hello <a href="https://example.com">world</a></p>`,
			want: "Hello world",
		},
		{
			name: "style attribute",
			html: `<p><span style="background-color: rgb(74, 134, 232);">Не упусти шанс заработать и подавай заявку на подработку!</span></p>`,
			want: "Не упусти шанс заработать и подавай заявку на подработку!",
		},
		{
			name: "html entities",
			html: `<p>Hello &amp; world &quot;test&quot;</p>`,
			want: `Hello & world "test"`,
		},
		{
			name: "multiple spaces",
			html: `<p>Hello     world</p>`,
			want: "Hello world",
		},
		{
			name: "empty html",
			html: ``,
			want: "",
		},
		{
			name: "only tags",
			html: `<div><p><b></b></p></div>`,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := StripHTML(tt.html)
			require.NoError(t, err)

			assert.Equal(t, tt.want, got)
		})
	}
}
