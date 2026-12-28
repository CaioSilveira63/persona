import { defaultValueCtx, Editor, editorViewCtx, prosePluginsCtx, remarkStringifyOptionsCtx, rootCtx } from '@milkdown/core';
import { clipboard } from '@milkdown/plugin-clipboard';
import { history } from '@milkdown/plugin-history';
import { commonmark, remarkPreserveEmptyLinePlugin } from '@milkdown/preset-commonmark';
import { gfm } from '@milkdown/preset-gfm';
import { getMarkdown } from '@milkdown/utils';

/** A headless rich-text markdown editor inside root. */
export async function createEditor(root, markdown, plugins) {
  const editor = await Editor.make()
    .config((ctx) => {
      ctx.set(rootCtx, root);
      ctx.set(defaultValueCtx, markdown);
      ctx.update(remarkStringifyOptionsCtx, (options) => ({ ...options, bullet: '-', rule: '-' }));
      ctx.update(prosePluginsCtx, (all) => [...all, ...plugins]);
    })
    .use(commonmark.filter((p) => !remarkPreserveEmptyLinePlugin.includes(p)))
    .use(gfm)
    .use(history)
    .use(clipboard)
    .create();
  return {
    view: () => editor.action((ctx) => ctx.get(editorViewCtx)),
    markdown: () => editor.action(getMarkdown()),
    run: (action) => editor.action(action),
    destroy: () => editor.destroy(),
  };
}
