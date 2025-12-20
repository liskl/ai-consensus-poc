import React from 'react';
import ReactDOM from 'react-dom/client';
import App from './App';

// Global styles
const style = document.createElement('style');
style.textContent = `
  * {
    box-sizing: border-box;
  }

  html, body {
    margin: 0;
    padding: 0;
    background-color: #0f0f1a;
  }

  ::-webkit-scrollbar {
    width: 8px;
    height: 8px;
  }

  ::-webkit-scrollbar-track {
    background: #1a1a2e;
  }

  ::-webkit-scrollbar-thumb {
    background: #333355;
    border-radius: 4px;
  }

  ::-webkit-scrollbar-thumb:hover {
    background: #444466;
  }

  textarea:focus, button:focus {
    outline: none;
    border-color: #4a90d9;
  }

  button:hover:not(:disabled) {
    background-color: #5a9fe9 !important;
  }
`;
document.head.appendChild(style);

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);
