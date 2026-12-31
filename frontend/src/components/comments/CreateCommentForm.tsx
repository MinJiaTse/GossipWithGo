import { useState } from "react";

import {
  Alert,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Stack,
  TextField,
} from "@mui/material";

import { api } from "../../api";

type CreateCommentFormProps = {
  postID: number;
  onCreated: () => void;
};

function CreateCommentForm({
  postID,
  onCreated,
}: CreateCommentFormProps) {
  const [open, setOpen] = useState(false);
  const [content, setContent] = useState("");
  const [error, setError] = useState("");

  function handleClose() {
    setOpen(false);
    setContent("");
    setError("");
  }

  async function handleSubmit() {
    if (content.trim() === "") {
      setError("Comment content is required");
      return;
    }

    try {
      await api.createComment(
        postID,
        content
      );

      onCreated();
      handleClose();
    } catch (error) {
      setError((error as Error).message);
    }
  }

  return (
    <>
      <Button
        variant="contained"
        onClick={() => setOpen(true)}
      >
        Add comment
      </Button>

      <Dialog
        open={open}
        onClose={handleClose}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>
          Add a comment
        </DialogTitle>

        <DialogContent>
          <Stack
            component="form"
            onSubmit={(event) => {
              event.preventDefault();
              void handleSubmit();
            }}
            spacing={2}
            sx={{ mt: 1 }}
          >
            <TextField
              label="Comment"
              value={content}
              onChange={(event) =>
                setContent(event.target.value)
              }
              multiline
              minRows={4}
              fullWidth
            />

            {error && (
              <Alert severity="error">
                {error}
              </Alert>
            )}

            <DialogActions>
              <Button onClick={handleClose}>
                Cancel
              </Button>

              <Button
                type="submit"
                variant="contained"
              >
                Add comment
              </Button>
            </DialogActions>
          </Stack>
        </DialogContent>
      </Dialog>
    </>
  );
}

export default CreateCommentForm;