package renderer

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/anyproto/anytype-heart/pkg/lib/pb/model"
	"github.com/stretchr/testify/require"
)

func cycleTestBlock(id string, children ...string) *model.Block {
	return &model.Block{Id: id, ChildrenIds: children, Content: &model.BlockContentOfText{
		Text: &model.BlockContentText{Text: id, Style: model.BlockContentText_Numbered},
	}}
}

func TestRecursiveBlockWalksSkipCycles(t *testing.T) {
	for _, tt := range []struct {
		name     string
		children []string
	}{
		{"self", []string{"a"}},
		{"ancestor", []string{"b"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := cycleTestBlock("a", tt.children...)
			b := cycleTestBlock("b", "a")
			r := NewTestRenderer(WithBlocksById(map[string]*model.Block{"a": a, "b": b})).Renderer
			r.Root = a
			r.BlockNumbers = make(map[string]int)

			blocks := r.traverseBlocks(r.BlocksById, "a", false)
			require.Equal(t, "a", blocks[0].Id)
			expected := 1
			if tt.name == "ancestor" {
				expected = 2
			}
			require.Len(t, blocks, expected)
			r.hydrateNumberBlocksInner([]*model.Block{a})
			require.Equal(t, 1, r.BlockNumbers["a"])

			var rendered bytes.Buffer
			require.NoError(t, r.RenderBlock("a").Render(context.Background(), &rendered))
			require.Equal(t, 1, strings.Count(rendered.String(), `id="a"`))
		})
	}
}

func TestTraverseAndRenderPreserveSharedAcyclicChildren(t *testing.T) {
	root := cycleTestBlock("root", "left", "right")
	left := cycleTestBlock("left", "shared")
	right := cycleTestBlock("right", "shared")
	shared := cycleTestBlock("shared")
	r := NewTestRenderer(WithBlocksById(map[string]*model.Block{
		"root": root, "left": left, "right": right, "shared": shared,
	})).Renderer
	r.Root = root
	r.BlockNumbers = make(map[string]int)
	blocks := r.traverseBlocks(r.BlocksById, "root", false)
	require.Len(t, blocks, 5)
	r.hydrateNumberBlocksInner([]*model.Block{root})
	require.Contains(t, r.BlockNumbers, "shared")
	var rendered bytes.Buffer
	require.NoError(t, r.RenderBlock("root").Render(context.Background(), &rendered))
	require.Equal(t, 2, strings.Count(rendered.String(), `id="shared"`))
}
