import { useEffect, useState } from "react";

import {
  Alert,
  Container,
  Stack, //to arrange elements
  Typography,
} from "@mui/material";

import { api } from "../api";
import type { Topic } from "../types";
import TopicCard from "../components/topics/TopicCard";
import CreateTopicForm from "../components/topics/CreateTopicForm";

//check if current user is logged in
type TopicsPageProps = {
  isLoggedIn: boolean;
};

function TopicsPage({
  isLoggedIn,
}: TopicsPageProps) {
  const [topics, setTopics] = useState<Topic[]>([]); //list of topics retrieved
  const [error, setError] = useState("");

  //effect to load topics
  //once when page loads
  useEffect(() => {
    async function loadTopics() {
      try {
        const result = await api.listTopics();
        setTopics(result);
      } catch (error) {
        setError((error as Error).message);
      }
    }

    void loadTopics();
  }, []);

  //if user creates a new topic, add on to the list
  function handleTopicCreated(topic: Topic) {
    setTopics((currentTopics) => [
      topic,
      ...currentTopics,
    ]);
  }

  //only logged in users can see the creation of topics form
  //display appropriate message if no topics yet
  //display topic cards
  return (
    <Container maxWidth="md" sx={{ py: 4 }}>
      <Stack spacing={2}>
        <Typography variant="h3">
          Topics
        </Typography>

        <Typography color="text.secondary">
          Discuss ideas, ask questions and share knowledge.
        </Typography>

        {error && (
          <Alert severity="error">
            {error}
          </Alert>
        )}

        {isLoggedIn && (
          <CreateTopicForm
            onCreated={handleTopicCreated}
          />
        )}

        {topics.map((topic) => (
          <TopicCard
            key={topic.id}
            topic={topic}
          />
        ))}

        {topics.length === 0 && (
          <Typography>
            No topics yet.
          </Typography>
        )}
      </Stack>
    </Container>
  );
}

export default TopicsPage;