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
import type { Post } from "../../types";

type CreatePostFormProps = {
  topicID: number;
  onCreated: (post: Post) => void;
};

//to accept a newly created post
function CreatePostForm({
  topicID,
  onCreated,
}: CreatePostFormProps) {
  const [open, setOpen] = useState(false);
  const [title, setTitle] = useState("");
  const [content, setContent] = useState("");
  const [error, setError] = useState("");

  function handleClose() {
    setOpen(false);
    setTitle("");
    setContent("");
    setError("");
  }

  async function handleSubmit() {
    if (title.trim() === "") {
        setError("Title is required");
        return;
    }

    if (content.trim() === "") {
        setError("Content is required");
        return;
    }

    try {
        const newPost = await api.createPost(
        topicID,
        title,
        content
        );

        onCreated(newPost);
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
        Create post
      </Button>
        
      <Dialog
        open={open}
        onClose={handleClose}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>
          Create a post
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
            {/* value of title and content changes as the user types*/}
            <TextField
              label="Title"
              value={title}
              onChange={(event) =>
                setTitle(event.target.value)
              }
              fullWidth
            />

            <TextField
              label="Content"
              value={content}
              onChange={(event) =>
                setContent(event.target.value)
              }
              multiline
              minRows={5}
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
                Create post
              </Button>
            </DialogActions>
          </Stack>
        </DialogContent>
      </Dialog>
    </>
  );
}

export default CreatePostForm;