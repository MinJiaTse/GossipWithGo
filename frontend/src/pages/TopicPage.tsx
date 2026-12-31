import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
//useParams reads dynamic values from the URL

import {
  Alert,
  Button,
  Card,
  CardContent,
  Container,
  Stack,
  Typography,
} from "@mui/material";
import { alpha } from "@mui/material/styles";

import { api } from "../api";
import type { Post, Topic } from "../types";
import CreatePostForm from "../components/posts/CreatePostForm"
import PostCard from "../components/posts/PostCard";

//check if current user is logged in
type TopicPageProps = {
  isLoggedIn: boolean;
};

function TopicPage({
  isLoggedIn,
}: TopicPageProps) {
  const { topicID } = useParams<{
    topicID: string;
  }>();
  //current topic
  const [topic, setTopic] = useState<Topic | null>(null);
  const [posts, setPosts] = useState<Post[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!topicID) {
      return;
    }

    const numericTopicID = Number(topicID);

    //loading posts
    async function loadTopicAndPosts() {
      try {
        //fetching topic and posts from backend
        const [topicResult, postsResult] =
          await Promise.all([
            api.getTopic(numericTopicID),
            api.listPosts(numericTopicID),
          ]);

        setTopic(topicResult);
        setPosts(postsResult);
      } catch (error) {
        setError((error as Error).message);
      }
    }

    void loadTopicAndPosts();
  }, [topicID]);

  //if user creates a new post, add on to the list
  function handlePostCreated(post: Post) {
    setPosts((currentPosts) => [
      post,
      ...currentPosts,
    ]);
  }

  return (
    <Container maxWidth="md" sx={{ py: 4 }}>
      <Stack spacing={2}>
        {/* go back to Topics page */}
        <Button
          component={Link}
          to="/"
          sx={{ alignSelf: "flex-start" }}
        >
          Back to topics
        </Button>

        {topic && (
          <Card sx={(theme) => ({
                mb: 3,
                backgroundColor: alpha(
                theme.palette.primary.main,
                0.08
              ),
              borderLeft: `6px solid ${
                theme.palette.primary.main
              }`,
              borderRight: `6px solid ${
                theme.palette.primary.main
              }`,
              boxShadow: 2,
            })}>
            <CardContent>
              <Typography variant="h5">
                {topic.name}
              </Typography>

              <Typography
                color="text.secondary"
                sx={{ mt: 1 }}
              >
                {topic.description}
              </Typography>
            </CardContent>
          </Card>
        )}

        {error && (
          <Alert severity="error">
            {error}
          </Alert>
        )}

        <Typography variant="h4">
          Posts
        </Typography>
        
        {isLoggedIn && (
          <CreatePostForm
            topicID={Number(topicID)}
            onCreated={handlePostCreated}
          />
        )}
        
        {/* change here for clickable posts to go into comments page */}
        {posts.map((post) => (
          <PostCard
            key={post.id}
            post={post}
          />
        ))}

        {posts.length === 0 && (
          <Typography>
            No posts in this topic yet.
          </Typography>
        )}
      </Stack>
    </Container>
  );
}

export default TopicPage;