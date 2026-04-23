import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import MainLayout from './components/MainLayout';
import RepoList from './pages/RepoList';
import RepoDetail from './pages/RepoDetail';
import GlobalConfig from './pages/GlobalConfig';

function App() {
  return (
    <ConfigProvider locale={zhCN}>
      <BrowserRouter basename="/web">
        <Routes>
          <Route element={<MainLayout />}>
            <Route path="/" element={<Navigate to="/repos" replace />} />
            <Route path="/repos" element={<RepoList />} />
            <Route path="/repos/:repoId" element={<RepoDetail />} />
            <Route path="/global" element={<GlobalConfig />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </ConfigProvider>
  );
}

export default App;
