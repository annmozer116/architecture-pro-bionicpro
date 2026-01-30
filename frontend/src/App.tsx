import React from 'react';
import { ReactKeycloakProvider } from '@react-keycloak/web';
import Keycloak, { KeycloakConfig } from 'keycloak-js';
import ReportPage from './components/ReportPage';
import { AuthProvider } from './context/AuthContext';
import NewReportPage from './components/NewReportPage';

const keycloakConfig: KeycloakConfig = {
  url: process.env.REACT_APP_KEYCLOAK_URL,
  realm: process.env.REACT_APP_KEYCLOAK_REALM || "",
  clientId: process.env.REACT_APP_KEYCLOAK_CLIENT_ID || ""
};

const keycloak = new Keycloak(keycloakConfig);

const App: React.FC = () => {
  return (
    // <ReactKeycloakProvider
    //   authClient={keycloak}
    //   initOptions={{
    //     onLoad: 'login-required', // или 'check-sso'
    //     pkceMethod: 'S256', // Включаем PKCE!
    //     checkLoginIframe: false, // Для PKCE лучше отключить
    //   }} >
    //   <div className="App">
    //     <ReportPage />
    //   </div>
    // </ReactKeycloakProvider >
    <AuthProvider>
      <div className="App">
        <NewReportPage
        />
      </div>
    </AuthProvider>
  );
};

export default App;