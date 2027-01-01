package renderer

import (
	"bytes"
	"context"
	"testing"

	"github.com/anyproto/anytype-heart/pkg/lib/pb/model"
	"github.com/stretchr/testify/require"
)

func TestPublishedEmbedTextIsEscaped(t *testing.T) {
	for _, processor := range []model.BlockContentLatexProcessor{
		model.BlockContentLatex_Latex, model.BlockContentLatex_Mermaid, model.BlockContentLatex_Graphviz,
	} {
		t.Run(processor.String(), func(t *testing.T) {
			r := NewTestRenderer().Renderer
			b := &model.Block{Id: "fixture", Content: &model.BlockContentOfLatex{Latex: &model.BlockContentLatex{
				Processor: processor, Text: `<span data-probe="fixture">content</span>`,
			}}}
			params := r.MakeEmbedRenderParams(b)
			require.False(t, params.IsIframe)
			var rendered bytes.Buffer
			require.NoError(t, RawEmbedTemplate(r, params).Render(context.Background(), &rendered))
			require.NotContains(t, rendered.String(), `<span data-probe=`)
			require.Contains(t, rendered.String(), `&lt;span`)
			if processor == model.BlockContentLatex_Mermaid {
				require.Contains(t, rendered.String(), `<div class="mermaidChart">`)
			}
		})
	}
}

func TestPublishedLinkMarksRequireSafeURLs(t *testing.T) {
	r := NewTestRenderer().Renderer
	mark := &model.BlockContentTextMark{Type: model.BlockContentTextMark_Link}
	for _, target := range []string{"data:text/plain,fixture", "file:///fixture", "//example.org/fixture"} {
		mark.Param = target
		require.Equal(t, "label", r.applyMark(0, "label", mark))
	}
	mark.Param = `https://example.org/?a=1&b="fixture"`
	result := r.applyMark(0, "label", mark)
	require.Contains(t, result, `href="https://example.org/?a=1&amp;b=&#34;fixture&#34;"`)
	mark.Param = "mailto:fixture@example.org"
	require.Contains(t, r.applyMark(0, "label", mark), `href="mailto:fixture@example.org"`)
}
