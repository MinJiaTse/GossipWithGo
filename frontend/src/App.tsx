//central frontend file
import { useState } from "react";

import {
  AppBar, //nav bar
  Button, 
  Toolbar, //layout container in the nav bar
  Typography,
} from "@mui/material";

import {
  BrowserRouter,
  Route,
  Routes,
} from "react-router-dom";

import { api } from "./api";
// components to be displayed
import AuthDialog from "./components/auth/AuthDialog";
import TopicsPage from "./pages/TopicsPage";
import TopicPage from "./pages/TopicPage";
import PostPage from "./pages/PostPage";

function App() {
  //creating state for current username
  const [username, setUsername] = useState<string | null>(
    localStorage.getItem("username")
  );

  const [authDialogOpen, setAuthDialogOpen] =
    useState(false);

  const [registerMode, setRegisterMode] =
    useState(false);

  const [authError, setAuthError] = useState("");

  //need to wait for backend response
  async function authenticate(
    inputUsername: string,
    password: string
  ) {
    try {
      //call register when it is registerMode, else call login
      const result = registerMode
        ? await api.register(inputUsername, password)
        : await api.login(inputUsername, password);

      localStorage.setItem("token", result.token);
      localStorage.setItem(
        "username",
        result.user.username
      );

      setUsername(result.user.username); //logged in and set username
      setAuthDialogOpen(false); //close dialog
      setAuthError("");
    } catch (error) {
      setAuthError((error as Error).message);
    }
  }

  function logout() { //remove login info from browser
    localStorage.removeItem("token");
    localStorage.removeItem("username");
    setUsername(null);
  }

  return (
    <BrowserRouter>
      <AppBar position="static">
        <Toolbar>
          <Typography
            variant="h6"
            sx={{ flexGrow: 1 }}
          >
            Gossip
          </Typography>

          {username ? (
            <>
              <Typography sx={{ mr: 2 }}>
                Hi, {username}
              </Typography>

              <Button
                color="inherit"
                onClick={logout}
              >
                Log out
              </Button>
            </>
          ) : (
            <Button
              color="inherit"
              onClick={() => {
                setRegisterMode(false);
                setAuthDialogOpen(true);
              }}
            >
              Log in
            </Button>
          )}
        </Toolbar>
      </AppBar>

      <Routes>
        {/* main topics page - to see all topics */}
        <Route path="/" element={
            <TopicsPage isLoggedIn={Boolean(username)}/>}/>
        
        {/* to see all posts related to the particular topic */}
        <Route path="/topics/:topicID" element={<TopicPage isLoggedIn={Boolean(username)}/>}/>
        
        
        {/* to see all comments related to the particular post */}
        <Route path="/topics/:topicId/posts/:postID" element={
            <PostPage isLoggedIn={Boolean(username)}/>}/>

      </Routes>

      <AuthDialog
        open={authDialogOpen}
        registerMode={registerMode}
        onClose={() => setAuthDialogOpen(false)}
        onSubmit={authenticate}
        onToggle={() =>
          setRegisterMode(!registerMode)
        }
      />

      {authError && (
        <Typography
          color="error"
          sx={{
            position: "fixed",
            bottom: 20,
            left: 20,
          }}
        >
          {authError}
        </Typography>
      )}
    </BrowserRouter>
  );
}

export default App;