import { put } from '../lib/api.js';
import { failed, toast } from '../lib/toast.svelte.js';
import { ask } from '../lib/ui.svelte.js';

/** Adds a secret, or replaces the value of an existing one. */
export async function editSecret(secret) {
  const values = await ask({
    title: secret ? `Replace ${secret.name}` : 'Add secret',
    description: secret ? 'The old value cannot be recovered.' : 'The name uses letters, digits, dots, dashes and underscores. The description is not encrypted.',
    confirm: 'Save',
    fields: [
      ...(secret ? [] : [{ name: 'name', label: 'Name', placeholder: 'api-token' }]),
      { name: 'description', label: 'Description', value: secret?.description, placeholder: 'What it is for' },
      { name: 'value', label: 'Value', type: 'textarea' },
    ],
  });
  if (!values) return false;
  try {
    const reply = await put('vault', { ...secret && { name: secret.name }, ...values });
    toast(reply.output.includes('WARNING') ? 'Saved, but this value is also written in a file. Remove it there.' : 'Secret saved', reply.output.includes('WARNING') ? 'error' : 'success');
    return true;
  } catch (error) {
    failed(error);
    return false;
  }
}
