"""the parts of a python file, read by python's own ast, as the tree the lens
reads: sys's outline.Node in JSON. ol carries this script and runs it on the
text on its stdin, which may be what ed holds unsaved
(`cmd/ol/4-render/07-python/01-python.go`).

    python3 -c "$(cat 03-script.py)" file.py < text
"""

import ast
import json
import sys

DEFS = (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)


def params(n) -> str:
    """a def's params: self and cls let go, a default over 10 characters
    =…, and * before keyword-only ones."""
    a = n.args
    positional = a.posonlyargs + a.args
    defaults = [None] * (len(positional) - len(a.defaults)) + a.defaults

    def given(d):
        if d is None:
            return ""
        text = ast.unparse(d)
        return "=" + (text if len(text) <= 10 else "…")

    out = [
        p.arg + given(d)
        for p, d in zip(positional, defaults)
        if p.arg not in ("self", "cls")
    ]
    if a.vararg:
        out.append("*" + a.vararg.arg)
    elif a.kwonlyargs:
        out.append("*")
    out += [p.arg + given(d) for p, d in zip(a.kwonlyargs, a.kw_defaults)]
    if a.kwarg:
        out.append("**" + a.kwarg.arg)
    return ", ".join(out)


def first_line(n) -> int:
    """a class's or a def's first line: its first decorator's, or its own."""
    return min([n.lineno] + [x.lineno for x in n.decorator_list])


def signature(n) -> tuple[list[str], str, str]:
    """a def line's parts: its decorators, its word, def or class, and,
    after its name, a def's params or a class's bases."""
    decos = ["@" + ast.unparse(x) for x in n.decorator_list]
    if isinstance(n, ast.ClassDef):
        bases = [ast.unparse(b) for b in n.bases] + [
            f"{k.arg}={ast.unparse(k.value)}"
            if k.arg
            else f"**{ast.unparse(k.value)}"
            for k in n.keywords
        ]
        return decos, "class", f"({', '.join(bases)})" if bases else ""
    word = "async def" if isinstance(n, ast.AsyncFunctionDef) else "def"
    return decos, word, f"({params(n)})"


def tree(name: str, source: str) -> list:
    """the module as the tree the lens reads (outline.Node): a class a part
    of kind type, a def one of kind func, its text its def line, its runs
    that text in pieces, its name of kind name; under it its docstring, a
    para a paragraph, then a class's own, its fields and its defs in the
    order written; the module's docstring first, its first paragraph the
    title. an id is name:n, n the line a part starts on, its first
    decorator's."""
    mod, lines = ast.parse(source), source.splitlines()

    def paras(n) -> list:
        """a docstring's paragraphs, each its lines run on, its id the line
        it starts on: get_docstring drops the lines before its text, a
        docstring's quotes alone on theirs, so they are counted back."""
        doc, out, lines = ast.get_docstring(n), [], []
        if not doc:
            return out
        raw = n.body[0].value.value
        before = raw[: len(raw) - len(raw.lstrip())]
        at = n.body[0].lineno + before.count("\n")
        for i, ln in enumerate(doc.split("\n") + [""]):
            if ln.strip():
                lines.append((at + i, ln.strip()))
            elif lines:
                start, text = lines[0][0], " ".join(t for _, t in lines)
                para = {"id": f"{name}:{start}", "kind": "para", "text": text}
                out.append(para)
                lines = []
        return out

    def value(n) -> dict:
        """a field a class's body assigns, a part of kind value, as Go's
        reader has a struct's: its text its first line as written, its
        name a run of it."""
        text = lines[n.lineno - 1][n.col_offset :].rstrip()
        target = n.targets[0] if isinstance(n, ast.Assign) else n.target
        field = {"id": f"{name}:{n.lineno}", "kind": "value", "text": text}
        if isinstance(target, ast.Name) and text.startswith(target.id):
            rest = {"text": text[len(target.id) :]}
            field["runs"] = [{"kind": "name", "text": target.id}, rest]
        return field

    def part(n) -> dict:
        decos, word, after = signature(n)
        before, called = " ".join(decos + [word]) + " ", n.name
        runs = [{"text": before}, {"kind": "name", "text": called}]
        runs += [{"text": after}] if after else []
        own = []
        if isinstance(n, ast.ClassDef):
            assigns = (ast.Assign, ast.AnnAssign)
            for c in n.body:
                if isinstance(c, DEFS):
                    own.append((first_line(c), part(c)))
                elif isinstance(c, assigns):
                    own.append((c.lineno, value(c)))
        return {
            "id": f"{name}:{first_line(n)}",
            "kind": "type" if isinstance(n, ast.ClassDef) else "func",
            "text": before + called + after,
            "runs": runs,
            "kids": paras(n) + [p for _, p in sorted(own, key=lambda o: o[0])],
        }

    top = paras(mod)
    if top:
        top[0]["kind"] = "title"
    return top + [part(n) for n in mod.body if isinstance(n, DEFS)]


name = sys.argv[1]
try:
    print(json.dumps(tree(name, sys.stdin.read())))
except SyntaxError as e:
    sys.exit(f"{name}:{e.lineno}: {e.msg}")
