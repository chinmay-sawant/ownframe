# Compare with MyGo

MyGo supports both a Go native UI layer and a web frontend loaded in the operating system's webview. OwnFrame renders HTML and CSS in process with Blinkless and paints onto Ebitengine, with no webview or JavaScript runtime.
These examples display the same plain text, `Hello world`, with no added styles.

## The same screen

### MyGo native UI

Inside a MyGo native view, `c` is the view's `*ui.Context`:

```go
ui.Text(c, "Hello world")
```

### MyGo web frontend

MyGo can also load an HTML page in the host operating system's webview:

```html
<div>Hello world</div>
```

See the [MyGo Text API](https://github.com/egoist/mygo/blob/main/docs/ui/text.md), [web frontend guide](https://github.com/egoist/mygo/blob/main/docs/frontend.md), and [getting started guide](https://github.com/egoist/mygo/blob/main/docs/getting-started.md).

### OwnFrame

```go
ownframe.Config{HTML: `<div>Hello world</div>`}
```

HTML describes the screen. Blinkless parses HTML and CSS in process, and Ebitengine supplies the window and drawing.

## Where the code lives

| You write | MyGo (native UI) | MyGo (web frontend) | OwnFrame |
|---|---|---|---|
| Screen | Go `ui` components | HTML in host webview | HTML templates or `ownframegen` |
| Styles | Go widget properties | Webview CSS | Blinkless CSS subset |
| App logic | Go state and handlers | JS/HTML plus Go backend | Go data and handlers in process |

For measured time and memory on the same table, see [Ownframe versus MyGo](ownframe-vs-mygo.md).
