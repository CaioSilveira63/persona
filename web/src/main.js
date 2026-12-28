import '@fontsource/stack-sans-notch/latin-500.css';
import '@fontsource/stack-sans-text/latin-400.css';
import '@fontsource/stack-sans-text/latin-500.css';
import '@fontsource/stack-sans-text/latin-600.css';
import './app.css';
import { mount } from 'svelte';
import App from './App.svelte';

mount(App, { target: document.getElementById('app') });
