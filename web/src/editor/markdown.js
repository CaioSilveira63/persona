// What the editor writes must stay the markdown the agents expect.
const frontmatter = /^---\n[\s\S]*?\n---\n/;

export function split(content) {
  const head = frontmatter.exec(content)?.[0] ?? '';
  return { head, body: content.slice(head.length) };
}

// Text in brackets is not a link unless something follows it, so it needs no
// escape. Code blocks are left as they are.
const unescapeBrackets = (markdown) =>
  markdown
    .split(/^(```[\s\S]*?^```)/m)
    .map((part, i) => (i % 2 ? part : part.replace(/\\\[([^\]\n]*)\](?![([:])/g, '[$1]')))
    .join('');

export function join(head, body) {
  const fixed = unescapeBrackets(body)
    // Empty paragraphs are written as a line break tag.
    .replace(/^<br \/>\n/gm, '');
  return head + (fixed.trim() ? fixed : '');
}
