import { Navigate, Route, Routes } from 'react-router-dom';
import { HomePage } from './pages/HomePage';
import { CompetitionDetailPage } from './pages/CompetitionDetailPage';

declare global { namespace JSX { interface IntrinsicElements { [elemName: string]: any } } }

export default function App() {
  return <Routes>
    <Route path="/" element={<HomePage />} />
    <Route path="/competitions/:id" element={<CompetitionDetailPage />} />
    <Route path="*" element={<Navigate to="/" replace />} />
  </Routes>;
}
