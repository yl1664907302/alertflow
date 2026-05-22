import '@douyinfe/semi-ui/react19-adapter';
import React from 'react';
import ReactDOM from 'react-dom/client';
import '@douyinfe/semi-ui/lib/es/_base/base.css';
import '@semi-bot/semi-theme-universedesign/semi.min.css';
import { initVChartSemiTheme } from '@visactor/vchart-semi-theme';
import './styles.css';
import { App } from './App';

initVChartSemiTheme();

ReactDOM.createRoot(document.getElementById('root') as HTMLElement).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
