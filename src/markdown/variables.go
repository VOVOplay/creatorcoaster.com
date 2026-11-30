package markdown

import (
	"bytes"
	"fmt"

	"github.com/VOVOplay/creatorcoaster.com/src/database"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type VariableExtension struct {
	channelPartialURL string
}

func (e *VariableExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithInlineParsers(
			util.Prioritized(&VariableParser{}, 500),         // tries this first
			util.Prioritized(&ChannelVariableParser{}, 499),  // then this
			util.Prioritized(&RoleUserVariableParser{}, 498), // and then this
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&CustomVariableRenderer{}, 500),
			util.Prioritized(&CustomChannelVariableRenderer{e.channelPartialURL}, 499),
			util.Prioritized(&CustomRoleUserVariableRenderer{}, 498),
		),
	)
}

// --- Normal Variable:

var KindVariable = ast.NewNodeKind("Variable")

type Variable struct {
	ast.BaseInline
	Name []byte
}

func NewVariable(name []byte) *Variable {
	return &Variable{
		Name: name,
	}
}

func (n *Variable) Kind() ast.NodeKind {
	return KindVariable
}

func (n *Variable) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// ---

type VariableParser struct{}

func (p *VariableParser) Trigger() []byte {
	return []byte{'{'}
}

func (p *VariableParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	// line is everything from { to the end of the line.
	line, _ := block.PeekLine()

	end := bytes.IndexByte(line, '}')
	if end < 0 {
		return nil // returning nil falls back to normal text
	}

	variableName := line[1:end]

	block.Advance(end + 1)

	return NewVariable(variableName)
}

// ---

type CustomVariableRenderer struct{}

func (r *CustomVariableRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindVariable, r.renderVariable)
}

func (r *CustomVariableRenderer) renderVariable(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		n := node.(*Variable)
		variable, err := database.GetVariableByName(string(n.Name))
		if err != nil {
			fmt.Fprintf(w, "{%v}", string(n.Name)) // "replicating" the original look, there might be a better way to do that but fuck that
			return ast.WalkContinue, nil
		}

		w.WriteString(variable.VariableContents)
	}

	return ast.WalkContinue, nil
}

// --- Channel Variable:

var KindChannelVariable = ast.NewNodeKind("ChannelVariable")

type ChannelVariable struct {
	ast.BaseInline
	Name []byte
}

func NewChannelVariable(name []byte) *ChannelVariable {
	return &ChannelVariable{
		Name: name,
	}
}

func (n *ChannelVariable) Kind() ast.NodeKind {
	return KindChannelVariable
}

func (n *ChannelVariable) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// ---

type ChannelVariableParser struct{}

func (p *ChannelVariableParser) Trigger() []byte {
	return []byte("{")
}

func (p *ChannelVariableParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, _ := block.PeekLine()

	// is it really {#
	if len(line) < 2 || line[1] != '#' {
		return nil
	}

	end := bytes.IndexByte(line, '}')
	if end == -1 { // not found
		return nil
	}

	channelVariableName := line[2:end]

	block.Advance(end + 1)

	return NewChannelVariable(channelVariableName)
}

// ---

type CustomChannelVariableRenderer struct {
	channelPartialURL string
}

func (r *CustomChannelVariableRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindChannelVariable, r.renderChannelVariable)
}

func (r *CustomChannelVariableRenderer) renderChannelVariable(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		n := node.(*ChannelVariable)

		channel, err := database.GetChannelVariableByName(string(n.Name))
		if err != nil {
			fmt.Fprintf(w, "{#%v}", string(n.Name)) // replicating the original look
			return ast.WalkContinue, nil
		}

		fmt.Fprintf(w, `<a href="%v%v" target="_blank"><span class="md-discord-mention"># %v</span></a>`, r.channelPartialURL, channel.ID, channel.ChannelName)
	}

	return ast.WalkContinue, nil
}

// --- Role/User Variables:

var KindRoleUserVariable = ast.NewNodeKind("RoleUserVariable")

type RoleUserVariable struct {
	ast.BaseInline
	Name []byte
}

func NewRoleUserVariable(name []byte) *RoleUserVariable {
	return &RoleUserVariable{
		Name: name,
	}
}

func (n *RoleUserVariable) Kind() ast.NodeKind {
	return KindRoleUserVariable
}

func (n *RoleUserVariable) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// ---

type RoleUserVariableParser struct{}

func (p *RoleUserVariableParser) Trigger() []byte {
	return []byte("{")
}

func (p *RoleUserVariableParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, _ := block.PeekLine()

	// is it really {@
	if len(line) < 2 || line[1] != '@' {
		return nil
	}

	end := bytes.IndexByte(line, '}')
	if end == -1 { // not found
		return nil
	}

	roleUserVariableName := line[2:end]

	block.Advance(end + 1)

	return NewRoleUserVariable(roleUserVariableName)
}

// ---

type CustomRoleUserVariableRenderer struct{}

func (r *CustomRoleUserVariableRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindRoleUserVariable, r.renderRoleUserVariable)
}

func (r *CustomRoleUserVariableRenderer) renderRoleUserVariable(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		n := node.(*RoleUserVariable)

		roleUserVariable, err := database.GetRoleUserVariableByName(string(n.Name))
		if err != nil {
			fmt.Fprintf(w, "{@%v}", string(n.Name)) // replicating the original look
			return ast.WalkContinue, nil
		}

		fmt.Fprintf(w, `<span class="md-discord-mention">@%v</span>`, roleUserVariable.RoleUserName)
	}

	return ast.WalkContinue, nil
}
