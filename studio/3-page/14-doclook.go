// docLook is a doc's look on the page, under the skeleton's local mark:
// rows in two columns, a name and what is said of it, lined up as the
// terminal lines them up; and a numbered item, whose number is its mark,
// with no dot.
const docLook = `
    li.num { list-style: none; }
    dl.rows {
      display: grid; grid-template-columns: max-content 1fr;
      gap: 4px 16px; margin: 0 0 12px;
    }
    dl.rows dt { font-weight: 600; }
    dl.rows dd { margin: 0; }
    dl.rows dd > p { margin: 0; }
`
