import React from "react";
import ReactDOM from "react-dom/client"; //connect react to html browser

//MUI tools
import {
  CssBaseline,
  ThemeProvider,
  createTheme,
} from "@mui/material";

import App from "./App";

//shared design theme
const theme = createTheme({
  palette: {
    mode: "light",
    primary: {
      main: "#5b4b8a", //main colour for components
    },
  },
  shape: {
    borderRadius: 10, //for rounded components
  },
});

//makes the theme available to all components inside it
//consistent css styling
ReactDOM.createRoot(
  document.getElementById("root")!
).render(
  <React.StrictMode>
    <ThemeProvider theme={theme}> 
      <CssBaseline />
      <App />
    </ThemeProvider>
  </React.StrictMode>
);