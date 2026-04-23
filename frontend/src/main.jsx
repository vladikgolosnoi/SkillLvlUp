import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.jsx'
import { DEFAULT_BASE_URL } from './api'

const backendUrl = localStorage.getItem('skilllvlup-base-url') || DEFAULT_BASE_URL
console.info(`[SkillLvlUp] Backend URL: ${backendUrl}`)

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
