// The blocks of the "/" menu.
import {
  createCodeBlockCommand,
  insertHrCommand,
  wrapInBlockquoteCommand,
  wrapInBulletListCommand,
  wrapInHeadingCommand,
  wrapInOrderedListCommand,
} from '@milkdown/preset-commonmark';
import { callCommand } from '@milkdown/utils';
import { itemAround, leaveLists } from './blocks.js';

function todo(editor) {
  editor.run(callCommand(wrapInBulletListCommand.key));
  const view = editor.view();
  const { $from } = view.state.selection;
  for (let depth = $from.depth; depth > 0; depth--) {
    const node = $from.node(depth);
    if (node.type.name !== 'list_item') continue;
    view.dispatch(view.state.tr.setNodeMarkup($from.before(depth), undefined, { ...node.attrs, checked: false }));
    return;
  }
}

const command = (command, payload) => (editor) => editor.run(callCommand(command.key, payload));

// In a list, another kind of block leaves the list first; the same kind stays.
const block = (run, list, checked = null) => (editor) => {
  const view = editor.view();
  const item = itemAround(view.state);
  if (item && item.list === list) return view.dispatch(view.state.tr.setNodeMarkup(item.pos, undefined, { ...item.node.attrs, checked }));
  leaveLists(view);
  run?.(editor);
};

export const blocks = [
  { label: 'Text', words: 'paragraph plain', icon: 'text', run: block() },
  { label: 'Heading 1', words: 'h1 title', sign: 'H1', keys: '#', run: block(command(wrapInHeadingCommand, 1)) },
  { label: 'Heading 2', words: 'h2', sign: 'H2', keys: '##', run: block(command(wrapInHeadingCommand, 2)) },
  { label: 'Heading 3', words: 'h3', sign: 'H3', keys: '###', run: block(command(wrapInHeadingCommand, 3)) },
  { label: 'To-do list', words: 'task checkbox', icon: 'todo', run: block(todo, 'bullet_list', false) },
  { label: 'Bulleted list', words: 'ul', icon: 'bullets', keys: '-', run: block(command(wrapInBulletListCommand), 'bullet_list') },
  { label: 'Numbered list', words: 'ol', icon: 'numbers', keys: '1.', run: block(command(wrapInOrderedListCommand), 'ordered_list') },
  { label: 'Image or file', words: 'photo picture pdf upload attachment', icon: 'upload', files: true },
  { label: 'Quote', words: 'blockquote', icon: 'quote', keys: '>', run: block(command(wrapInBlockquoteCommand)) },
  { label: 'Code', words: 'block', icon: 'code', keys: '```', run: block(command(createCodeBlockCommand)) },
  { label: 'Divider', words: 'line hr', icon: 'line', keys: '---', run: block(command(insertHrCommand)) },
];
