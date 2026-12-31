//handles the login and registration forms

import { useState } from "react";

import {
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Stack,
  TextField,
} from "@mui/material";

//requires data from parent App.tsx
type AuthDialogProps = {
  open: boolean;
  registerMode: boolean;
  onClose: () => void;
  onSubmit: (
    username: string,
    password: string
  ) => void;
  onToggle: () => void;
};

function AuthDialog({
  open,
  registerMode,
  onClose,
  onSubmit,
  onToggle,
}: AuthDialogProps) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  function handleSubmit() {
    onSubmit(username, password);
  }

  return (
    <Dialog open={open} onClose={onClose}>
      {/* changes based on register / login mode */}
      <DialogTitle>
        {registerMode
          ? "Create account"
          : "Log in"}
      </DialogTitle>
      
      {/* form */}
      <DialogContent>
        <Stack spacing={2} sx={{ mt: 1, minWidth: 320 }}>
          <TextField
            label="Username"
            value={username}
            onChange={(event) =>
              setUsername(event.target.value)
            }
          />

          <TextField
            label="Password"
            type="password"
            value={password}
            onChange={(event) =>
              setPassword(event.target.value)
            }
          />
        </Stack>
      </DialogContent>

      <DialogActions>
        <Button onClick={onToggle}>
          {registerMode
            ? "Already have an account"
            : "Create account"}
        </Button>

        <Button
          variant="contained"
          onClick={handleSubmit}
        >
          {registerMode ? "Register" : "Log in"}
        </Button>
      </DialogActions>
    </Dialog>
  );
}

export default AuthDialog;