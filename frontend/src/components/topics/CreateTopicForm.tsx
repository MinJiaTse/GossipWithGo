import { useState } from "react";

import {
  Alert,
  Button,
  Card,
  CardContent,
  Stack,
  TextField,
  Typography,
} from "@mui/material";

import { api } from "../../api";
import type { Topic } from "../../types";

//to accept a newly created topic
type CreateTopicFormProps = {
  onCreated: (topic: Topic) => void;
};

function CreateTopicForm({
  onCreated,
}: CreateTopicFormProps) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [error, setError] = useState("");

  async function handleSubmit() {
    //validation
    if (name.trim() === "") {
      setError("Topic name is required");
      return;
    }

    try {
      const topic = await api.createTopic(
        name,
        description
      );

      onCreated(topic);
      //reset variables
      setName("");
      setDescription("");
      setError("");
    } catch (error) {
      setError((error as Error).message);
    }
  }

  return (
    <Card>
      <CardContent>
        <Typography variant="h6">
          Create a topic
        </Typography>

        <Stack spacing={2} sx={{ mt: 2 }}>
          <TextField
            label="Name"
            value={name}
            /* value of name and description changes as the user types*/
            onChange={(event) =>
              setName(event.target.value)
            }
          />

          <TextField
            label="Description"
            value={description}
            onChange={(event) =>
              setDescription(event.target.value)
            }
          />

          <Button
            variant="contained"
            onClick={handleSubmit}
          >
            Create topic
          </Button>

          {error && (
            <Alert severity="error">
              {error}
            </Alert>
          )}
        </Stack>
      </CardContent>
    </Card>
  );
}

export default CreateTopicForm;