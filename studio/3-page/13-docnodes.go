// docNodes is a doc's page's last node: the text it was read from, folded,
// with how it is read; then the page's main ends. Filled with the text's
// path twice, and the text.
const docNodes = `
    <details id="source">
      <summary><h2>Read from %s</h2></summary>
      <div>
        <p>
          Its parts as the reader for its kind reads them, a note's as its
          writer marks them and a program's its declarations, each set for
          the eye. <code>studio render %s</code> sets it.
        </p>
        <pre>%s</pre>
      </div>
    </details>
  </main>`
