import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import '@fontsource/noto-sans-sc/400.css';
import '@fontsource/noto-sans-sc/500.css';
import '@fontsource/noto-sans-sc/700.css';
import '@fontsource/material-symbols-outlined/400.css';
import '@m3e/web/theme';
import '@m3e/web/button';
import '@m3e/web/icon-button';
import '@m3e/web/card';
import '@m3e/web/chips';
import '@m3e/web/segmented-button';
import '@m3e/web/search';
import '@m3e/web/dropdown';
import '@m3e/web/option';
import '@m3e/web/heading';
import '@m3e/web/divider';
import '@m3e/web/paginator';
import App from './App';
import './styles/global.css';

createRoot(document.getElementById('root')!).render(
  <StrictMode><BrowserRouter><App /></BrowserRouter></StrictMode>,
);

