package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui/editor"
)

func makeSnippet(label, detail, body string) editor.Completion {
	sn, err := editor.ParseSnippet(body)
	if err != nil {
		panic("invalid snippet " + label + ": " + err.Error())
	}
	return editor.Completion{
		Label:   label,
		Detail:  detail,
		Kind:    editor.CompletionSnippet,
		Snippet: sn,
	}
}

var (
	langKeywords = map[string][]string{
		"Go": {
			"break", "case", "chan", "const", "continue", "default", "defer", "else",
			"fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
			"map", "package", "range", "return", "select", "struct", "switch", "type", "var",
			"append", "cap", "clear", "close", "copy", "delete", "len", "make", "max", "min",
			"new", "panic", "recover", "error", "string", "bool", "byte", "rune", "any",
			"int", "int32", "int64", "uint", "uint64", "float32", "float64", "nil", "true", "false",
			"context.Background()", "context.Context", "fmt.Println", "fmt.Sprintf", "fmt.Errorf",
			"errors.New", "errors.Is", "errors.As", "strings.Contains", "strings.HasPrefix",
			"strings.TrimSpace", "filepath.Join", "os.ReadFile", "os.WriteFile",
		},
		"JavaScript": {
			"async", "await", "break", "case", "catch", "class", "const", "continue",
			"default", "delete", "else", "export", "extends", "false", "finally", "for",
			"from", "function", "if", "import", "in", "instanceof", "let", "new", "null",
			"of", "return", "static", "super", "switch", "this", "throw", "true", "try",
			"typeof", "undefined", "void", "while", "yield", "Promise", "Array", "Object",
			"Map", "Set", "JSON.stringify", "JSON.parse", "console.log", "console.error",
		},
		"TypeScript": {
			"async", "await", "boolean", "break", "case", "catch", "class", "const",
			"continue", "declare", "default", "else", "enum", "export", "extends", "false",
			"finally", "for", "from", "function", "if", "implements", "import", "in",
			"interface", "keyof", "let", "namespace", "never", "new", "null", "number",
			"of", "private", "protected", "public", "readonly", "Record", "Partial", "Pick",
			"Omit", "Promise", "return", "static", "string", "switch", "this", "throw",
			"true", "try", "type", "typeof", "undefined", "unknown", "void", "while",
			"console.log", "JSON.stringify", "JSON.parse",
		},
		"Python": {
			"False", "None", "True", "and", "as", "assert", "async", "await", "break",
			"class", "continue", "def", "del", "elif", "else", "except", "finally", "for",
			"from", "global", "if", "import", "in", "is", "lambda", "nonlocal", "not", "or",
			"pass", "raise", "return", "try", "while", "with", "yield", "match", "case",
			"print", "len", "range", "enumerate", "zip", "dict", "list", "set", "tuple",
			"str", "int", "float", "bool", "isinstance", "dataclass", "Path", "Optional",
		},
		"Rust": {
			"as", "async", "await", "break", "const", "continue", "crate", "else", "enum",
			"extern", "false", "fn", "for", "if", "impl", "in", "let", "loop", "match",
			"mod", "move", "mut", "pub", "ref", "return", "self", "Self", "static", "struct",
			"super", "trait", "true", "type", "unsafe", "use", "where", "while",
			"Option", "Result", "Some", "None", "Ok", "Err", "String", "Vec", "HashMap",
			"println!", "format!", "vec!", "unwrap_or_default",
		},
		"Java": {
			"abstract", "boolean", "break", "byte", "case", "catch", "char", "class",
			"continue", "default", "do", "double", "else", "enum", "extends", "false",
			"final", "finally", "float", "for", "if", "implements", "import", "instanceof",
			"int", "interface", "long", "new", "null", "package", "private", "protected",
			"public", "record", "return", "short", "static", "super", "switch", "this",
			"throw", "throws", "true", "try", "var", "void", "while", "String", "List",
			"Map", "Optional", "System.out.println",
		},
		"C": {
			"auto", "break", "case", "char", "const", "continue", "default", "do", "double",
			"else", "enum", "extern", "float", "for", "goto", "if", "inline", "int", "long",
			"register", "return", "short", "signed", "sizeof", "static", "struct", "switch",
			"typedef", "union", "unsigned", "void", "volatile", "while", "size_t", "uint32_t",
			"int64_t", "printf", "fprintf", "malloc", "free", "memcpy", "NULL",
		},
		"C++": {
			"auto", "bool", "break", "case", "catch", "class", "const", "constexpr",
			"continue", "default", "delete", "double", "else", "enum", "explicit", "false",
			"float", "for", "if", "inline", "int", "namespace", "new", "noexcept", "nullptr",
			"override", "private", "protected", "public", "return", "sizeof", "static",
			"struct", "switch", "template", "this", "throw", "true", "try", "typename",
			"using", "virtual", "void", "while", "std::string", "std::vector", "std::map",
			"std::unique_ptr", "std::shared_ptr", "std::cout", "std::endl",
		},
		"SQL": {
			"SELECT", "FROM", "WHERE", "JOIN", "INNER JOIN", "LEFT JOIN", "RIGHT JOIN",
			"ON", "GROUP BY", "ORDER BY", "HAVING", "LIMIT", "OFFSET", "INSERT INTO",
			"VALUES", "UPDATE", "SET", "DELETE FROM", "CREATE TABLE", "ALTER TABLE",
			"DROP TABLE", "PRIMARY KEY", "FOREIGN KEY", "NOT NULL", "DEFAULT", "DISTINCT",
			"AS", "AND", "OR", "IN", "NOT IN", "BETWEEN", "LIKE", "IS NULL", "IS NOT NULL",
			"COUNT(*)", "SUM", "AVG", "MIN", "MAX", "CASE", "WHEN", "THEN", "ELSE", "END",
			"UNION ALL", "WITH",
		},
		"Shell": {
			"if", "then", "elif", "else", "fi", "for", "in", "do", "done", "while", "until",
			"case", "esac", "function", "local", "export", "readonly", "return", "exit",
			"echo", "printf", "set -euo pipefail", "trap", "shift",
		},
		"HTML": {
			"<!DOCTYPE html>", "<html>", "<head>", "<body>", "<div>", "<span>", "<section>",
			"<header>", "<main>", "<footer>", "<article>", "<button>", "<input>", "<form>",
			"<table", "<thead>", "<tbody>", "<tr>", "<td>", "<a href=\"\">", "<img src=\"\" alt=\"\" />",
		},
		"CSS": {
			"display", "flex", "grid", "align-items", "justify-content", "gap", "padding",
			"margin", "border", "border-radius", "background", "color", "font-size",
			"font-weight", "position", "relative", "absolute", "overflow", "transition",
			"box-shadow", "opacity", "cursor", "z-index",
		},
		"YAML": {"true", "false", "null", "version", "name", "steps", "env", "jobs", "runs-on"},
		"TOML": {"true", "false", "name", "version", "dependencies"},
	}

	langSnippets = map[string][]editor.Completion{
		"Go": {
			makeSnippet("func", "snippet · 函数定义", "func ${1:name}(${2:args}) ${3:error} {\n\t$0\n}"),
			makeSnippet("iferr", "snippet · 错误检查", "if err != nil {\n\treturn ${1:err}\n}$0"),
			makeSnippet("forr", "snippet · for-range 循环", "for ${1:i}, ${2:v} := range ${3:items} {\n\t$0\n}"),
			makeSnippet("struct", "snippet · 结构体定义", "type ${1:Name} struct {\n\t${2:Field} ${3:string}\n}$0"),
			makeSnippet("iface", "snippet · 接口定义", "type ${1:Name} interface {\n\t${2:Do}() ${3:error}\n}$0"),
			makeSnippet("testfn", "snippet · 单元测试", "func Test${1:Name}(t *testing.T) {\n\t$0\n}"),
			makeSnippet("main", "snippet · main 入口", "func main() {\n\t$0\n}"),
			makeSnippet("switch", "snippet · switch 分支", "switch ${1:v} {\ncase ${2:val}:\n\t$0\ndefault:\n}"),
		},
		"JavaScript": {
			makeSnippet("fn", "snippet · 函数", "function ${1:name}(${2:args}) {\n\t$0\n}"),
			makeSnippet("afn", "snippet · 异步函数", "async function ${1:name}(${2:args}) {\n\t$0\n}"),
			makeSnippet("clg", "snippet · console.log", "console.log(${1:value})$0"),
			makeSnippet("tryc", "snippet · try/catch", "try {\n\t${1}\n} catch (${2:err}) {\n\t$0\n}"),
			makeSnippet("imp", "snippet · import", "import { ${2:item} } from '${1:module}'$0"),
		},
		"TypeScript": {
			makeSnippet("fn", "snippet · 函数", "function ${1:name}(${2:args}): ${3:void} {\n\t$0\n}"),
			makeSnippet("afn", "snippet · 异步函数", "async function ${1:name}(${2:args}): Promise<${3:void}> {\n\t$0\n}"),
			makeSnippet("iface", "snippet · interface", "interface ${1:Name} {\n\t${2:id}: ${3:string}\n}$0"),
			makeSnippet("clg", "snippet · console.log", "console.log(${1:value})$0"),
			makeSnippet("tryc", "snippet · try/catch", "try {\n\t${1}\n} catch (${2:err}) {\n\t$0\n}"),
			makeSnippet("imp", "snippet · import", "import { ${2:item} } from '${1:module}'$0"),
		},
		"Python": {
			makeSnippet("def", "snippet · 定义函数", "def ${1:name}(${2:args}):\n\t$0"),
			makeSnippet("cls", "snippet · 定义类", "class ${1:Name}:\n\tdef __init__(self${2:, arg}):\n\t\t$0"),
			makeSnippet("ifmain", "snippet · 脚本入口", "if __name__ == \"__main__\":\n\t${1:main()}$0"),
			makeSnippet("withopen", "snippet · 打开文件", "with open(${1:\"file.txt\"}, \"${2:r}\", encoding=\"utf-8\") as ${3:f}:\n\t$0"),
			makeSnippet("try", "snippet · try/except", "try:\n\t${1:pass}\nexcept ${2:Exception} as e:\n\t$0"),
		},
		"Rust": {
			makeSnippet("fn", "snippet · 函数", "fn ${1:name}(${2:args}) -> ${3:Result<()>} {\n\t$0\n}"),
			makeSnippet("match", "snippet · 模式匹配", "match ${1:expr} {\n\t${2:pat} => $0,\n\t_ => {},\n}"),
			makeSnippet("impl", "snippet · impl 块", "impl ${1:Type} {\n\t$0\n}"),
			makeSnippet("test", "snippet · 单元测试", "#[test]\nfn ${1:test_name}() {\n\t$0\n}"),
		},
		"SQL": {
			makeSnippet("sel", "snippet · SELECT 查询", "SELECT ${1:*}\nFROM ${2:table_name}\nWHERE ${3:1 = 1}\nLIMIT ${4:100};$0"),
			makeSnippet("ins", "snippet · INSERT 插入", "INSERT INTO ${1:table_name} (${2:col1, col2})\nVALUES (${3:val1, val2});$0"),
			makeSnippet("upd", "snippet · UPDATE 更新", "UPDATE ${1:table_name}\nSET ${2:col} = ${3:val}\nWHERE ${4:id = 1};$0"),
			makeSnippet("ctbl", "snippet · CREATE TABLE", "CREATE TABLE ${1:table_name} (\n\tid BIGINT PRIMARY KEY,\n\t${2:name} VARCHAR(128) NOT NULL\n);$0"),
		},
		"Shell": {
			makeSnippet("bash", "snippet · Bash 脚本头", "#!/usr/bin/env bash\nset -euo pipefail\n\n$0"),
			makeSnippet("if", "snippet · if 判断", "if [[ ${1:-f \"\\$file\"} ]]; then\n\t$0\nfi"),
			makeSnippet("for", "snippet · for 循环", "for ${1:item} in ${2:\"\\$@\"}; do\n\t$0\ndone"),
		},
		"Java": {
			makeSnippet("class", "snippet · 类定义", "public class ${1:Main} {\n\t$0\n}"),
			makeSnippet("main", "snippet · main 方法", "public static void main(String[] args) {\n\t$0\n}"),
			makeSnippet("sout", "snippet · System.out.println", "System.out.println(${1:value});$0"),
		},
		"C": {
			makeSnippet("main", "snippet · main 函数", "int main(int argc, char **argv) {\n\t$0\n\treturn 0;\n}"),
			makeSnippet("for", "snippet · for 循环", "for (int ${1:i} = 0; ${1:i} < ${2:n}; ${1:i}++) {\n\t$0\n}"),
		},
		"C++": {
			makeSnippet("main", "snippet · main 函数", "int main() {\n\t$0\n\treturn 0;\n}"),
			makeSnippet("for", "snippet · 范围循环", "for (const auto& ${1:item} : ${2:items}) {\n\t$0\n}"),
		},
	}

	// Obsidian-style Markdown slash commands (triggered by typing "/" or Ctrl+Space).
	markdownSlashSnippets = []editor.Completion{
		makeSnippet("/table", "Markdown · 插入表格", "| ${1:列 1} | ${2:列 2} | ${3:列 3} |\n| --- | --- | --- |\n| ${4:内容} | ${5:内容} | ${6:内容} |\n$0"),
		makeSnippet("/code", "Markdown · 插入代码块", "```${1:go}\n$0\n```"),
		makeSnippet("/todo", "Markdown · 插入待办事项", "- [ ] ${1:待办事项}$0"),
		makeSnippet("/callout", "Markdown · 插入提示引用块", "> **${1:提示}**：${2:在此输入重点说明}\n$0"),
		makeSnippet("/quote", "Markdown · 插入引用", "> ${1:引用内容}$0"),
		makeSnippet("/h1", "Markdown · 一级标题", "# ${1:标题}$0"),
		makeSnippet("/h2", "Markdown · 二级标题", "## ${1:二级标题}$0"),
		makeSnippet("/h3", "Markdown · 三级标题", "### ${1:三级标题}$0"),
		makeSnippet("/hr", "Markdown · 分隔线", "---\n$0"),
		makeSnippet("/link", "Markdown · 链接", "[${1:链接文本}](${2:https://})$0"),
		makeSnippet("/img", "Markdown · 图片引用", "![${1:图片描述}](${2:assets/image.png})$0"),
	}
)

// effectiveLanguageName resolves the active syntax language name for tab.
func effectiveLanguageName(tab *editorTab) string {
	if tab == nil || tab.Code == nil || tab.Code.Buffer == nil {
		return ""
	}
	if l := tab.Code.Buffer.Language(); l != nil && l.Name != "" {
		return l.Name
	}
	if tab.Language != "" && tab.Language != "自动" && tab.Language != "纯文本" {
		return tab.Language
	}
	return ""
}

// slashCommandSpan detects an Obsidian-style "/cmd" token immediately before
// offset on the same line (preceded by line start or whitespace).
func slashCommandSpan(buf *editor.Buffer, offset int) (start int, prefix string, ok bool) {
	if buf == nil || offset <= 0 || offset > buf.Len() {
		return 0, "", false
	}
	pos := buf.Pos(offset)
	line := buf.Line(pos.Line)
	col := min(pos.Col, len(line))
	i := col
	for i > 0 {
		ch := line[i-1]
		if ch == '/' {
			if i == 1 || line[i-2] == ' ' || line[i-2] == '\t' {
				return buf.Offset(editor.Pos{Line: pos.Line, Col: i - 1}), line[i-1 : col], true
			}
			return 0, "", false
		}
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '_' || ch == '-') {
			return 0, "", false
		}
		i--
	}
	return 0, "", false
}

// buildCompletions computes smart code / Markdown completions for the given request.
func (e *editorWindow) buildCompletions(tab *editorTab, r editor.CompletionRequest) (start int, items []editor.Completion) {
	if tab == nil || tab.Kind != tabKindText || tab.Code == nil || tab.Code.Buffer == nil {
		return 0, nil
	}
	buf := tab.Code.Buffer
	lang := effectiveLanguageName(tab)

	// 1. Markdown / untitled note: support Obsidian-style "/slash" commands without
	// interrupting normal prose typing.
	if isMarkdownLiveTab(tab) || lang == "Markdown" {
		if slashStart, slashPrefix, ok := slashCommandSpan(buf, r.Offset); ok {
			lp := strings.ToLower(slashPrefix)
			var out []editor.Completion
			for _, item := range markdownSlashSnippets {
				if strings.HasPrefix(strings.ToLower(item.Label), lp) {
					out = append(out, item)
				}
			}
			return slashStart, out
		}
		if !r.Explicit {
			return 0, nil
		}
		// Explicit Ctrl+Space in Markdown offers both slash templates and document words.
		out := append([]editor.Completion(nil), markdownSlashSnippets...)
		out = append(out, bufferWordCompletions(buf, r.Offset, r.Prefix, nil)...)
		return r.Offset - len(r.Prefix), out
	}

	// 2. Code files: require >=2 chars when typing automatically (or >=1 after '.', or Ctrl+Space).
	afterDot := r.Offset-len(r.Prefix) > 0 && buf.Slice(r.Offset-len(r.Prefix)-1, r.Offset-len(r.Prefix)) == "."
	if !r.Explicit && len(r.Prefix) < 2 && !(afterDot && len(r.Prefix) >= 1) {
		return 0, nil
	}

	start = r.Offset - len(r.Prefix)
	seen := map[string]bool{}
	var out []editor.Completion

	// Language snippets first (tab-stop templates).
	if snippets, ok := langSnippets[lang]; ok {
		for _, sn := range snippets {
			seen["sn:"+sn.Label] = true
			out = append(out, sn)
		}
	}

	// Language keywords & standard library symbols.
	if kws, ok := langKeywords[lang]; ok {
		for _, kw := range kws {
			if seen[kw] {
				continue
			}
			seen[kw] = true
			kind := editor.CompletionKeyword
			detail := lang + " keyword"
			if strings.Contains(kw, ".") || strings.HasSuffix(kw, ")") || strings.HasSuffix(kw, "!") {
				kind = editor.CompletionFunction
				detail = lang + " stdlib"
			} else if len(kw) > 0 && kw[0] >= 'A' && kw[0] <= 'Z' && lang != "SQL" {
				kind = editor.CompletionType
				detail = lang + " type"
			}
			out = append(out, editor.Completion{Label: kw, Kind: kind, Detail: detail})
		}
	}

	// Identifiers defined in the current buffer (and any other open tabs of the same language).
	out = append(out, bufferWordCompletions(buf, r.Offset, r.Prefix, seen)...)
	if e.model != nil && lang != "" {
		for _, other := range e.model.Tabs {
			if other == tab || other.Kind != tabKindText || other.Code == nil || effectiveLanguageName(other) != lang {
				continue
			}
			out = append(out, bufferWordCompletions(other.Code.Buffer, -1, "", seen)...)
		}
	}

	// Filter loosely by case-insensitive prefix/substring when typing so popup stays relevant.
	if r.Prefix != "" {
		lp := strings.ToLower(r.Prefix)
		filtered := out[:0]
		for _, item := range out {
			if strings.Contains(strings.ToLower(item.Label), lp) {
				filtered = append(filtered, item)
			}
		}
		out = filtered
	}
	if len(out) == 0 {
		return start, nil
	}

	lp := strings.ToLower(r.Prefix)
	slices.SortStableFunc(out, func(a, b editor.Completion) int {
		aPref := lp != "" && strings.HasPrefix(strings.ToLower(a.Label), lp)
		bPref := lp != "" && strings.HasPrefix(strings.ToLower(b.Label), lp)
		if aPref != bPref {
			if aPref {
				return -1
			}
			return 1
		}
		aSn := a.Kind == editor.CompletionSnippet
		bSn := b.Kind == editor.CompletionSnippet
		if aSn != bSn {
			if aSn {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label))
	})
	if len(out) > 60 {
		out = out[:60]
	}
	return start, out
}

func bufferWordCompletions(buf *editor.Buffer, caretOffset int, activePrefix string, seen map[string]bool) []editor.Completion {
	if buf == nil {
		return nil
	}
	if seen == nil {
		seen = map[string]bool{}
	}
	text := buf.String()
	// Avoid scanning megabyte buffers on every keystroke.
	if len(text) > 512<<10 {
		text = text[:512<<10]
	}
	var out []editor.Completion
	wordStart := -1
	for i, r := range text {
		isIdent := unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
		if isIdent {
			if wordStart < 0 {
				wordStart = i
			}
			continue
		}
		if wordStart >= 0 {
			emitWord(text[wordStart:i], wordStart, i, caretOffset, activePrefix, seen, &out)
			wordStart = -1
		}
	}
	if wordStart >= 0 {
		emitWord(text[wordStart:], wordStart, len(text), caretOffset, activePrefix, seen, &out)
	}
	return out
}

func emitWord(w string, start, end, caretOffset int, activePrefix string, seen map[string]bool, out *[]editor.Completion) {
	if len(w) < 3 || seen[w] {
		return
	}
	// Skip pure numbers.
	if w[0] >= '0' && w[0] <= '9' {
		return
	}
	// Skip the exact token currently being typed at the caret.
	if caretOffset >= 0 && start <= caretOffset && caretOffset <= end && w == activePrefix {
		return
	}
	seen[w] = true
	*out = append(*out, editor.Completion{
		Label:  w,
		Kind:   editor.CompletionText,
		Detail: "标识符",
	})
}

// onEditorHover displays lightweight symbol occurrence & language info when
// resting the pointer on an identifier in code files.
func (e *editorWindow) onEditorHover(tab *editorTab, r editor.HoverRequest) {
	if tab == nil || tab.Kind != tabKindText || tab.Code == nil || tab.Code.Buffer == nil {
		return
	}
	lang := effectiveLanguageName(tab)
	if lang == "" || lang == "Markdown" {
		return
	}
	buf := tab.Code.Buffer
	word, start, end := identifierAt(buf, r.Offset)
	if len(word) < 2 {
		return
	}
	count := countWholeWord(buf.String(), word)
	role := "标识符"
	if kws, ok := langKeywords[lang]; ok && slices.Contains(kws, word) {
		role = lang + " 关键字/内置"
	}
	info := fmt.Sprintf("%s  ·  %s  ·  当前文件出现 %d 次", word, role, count)
	tab.Code.ShowHover(start, end, info, nil)
}

func identifierAt(buf *editor.Buffer, off int) (string, int, int) {
	if buf == nil || off < 0 || off > buf.Len() {
		return "", 0, 0
	}
	p := buf.Pos(off)
	line := buf.Line(p.Line)
	isWord := func(c byte) bool {
		return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
	}
	a, z := min(p.Col, len(line)), min(p.Col, len(line))
	for a > 0 && isWord(line[a-1]) {
		a--
	}
	for z < len(line) && isWord(line[z]) {
		z++
	}
	if a == z {
		return "", 0, 0
	}
	lineStart := buf.Offset(editor.Pos{Line: p.Line})
	return line[a:z], lineStart + a, lineStart + z
}

func countWholeWord(text, word string) int {
	if word == "" || len(text) > 512<<10 {
		return 0
	}
	isWord := func(c byte) bool {
		return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
	}
	count := 0
	for idx := 0; idx < len(text); {
		pos := strings.Index(text[idx:], word)
		if pos < 0 {
			break
		}
		abs := idx + pos
		end := abs + len(word)
		leftOK := abs == 0 || !isWord(text[abs-1])
		rightOK := end == len(text) || !isWord(text[end])
		if leftOK && rightOK {
			count++
		}
		idx = end
	}
	return count
}
