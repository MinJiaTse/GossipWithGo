import { useEffect, useState } from "react";

import {
  Link,
  useParams,
} from "react-router-dom";

import {
  Alert,
  Button,
  Card,
  CardContent,
  Container,
  Stack,
  Typography,
} from "@mui/material";

import { api } from "../api";
import { alpha } from "@mui/material/styles";

import type {
  Comment,
  Post,
} from "../types";

import CreateCommentForm from
  "../components/comments/CreateCommentForm";
import CommentCard from
  "../components/comments/CommentCard";

type PostPageProps = {
  isLoggedIn: boolean;
};

function PostPage({
  isLoggedIn,
}: PostPageProps) {
  const {
    postID,
  } = useParams<{
    topicID: string;
    postID: string;
  }>();

  const [post, setPost] =
    useState<Post | null>(null);

  const [comments, setComments] =
    useState<Comment[]>([]);

  const [error, setError] =
    useState("");

  useEffect(() => {
    if (!postID) {
      return;
    }

    const numericPostID = Number(postID);

    if (
      !Number.isInteger(numericPostID) ||
      numericPostID <= 0
    ) {
      setError("Invalid post ID");
      return;
    }

    async function loadPostAndComments() {
      try {
        const [
          postResult,
          commentsResult,
        ] = await Promise.all([
          api.getPostForComments(numericPostID),
          api.listComments(numericPostID),
        ]);

        setPost(postResult);
        setComments(commentsResult);
        setError("");
      } catch (error) {
        setError((error as Error).message);
      }
    }

    void loadPostAndComments();
  }, [postID]);

  async function handleCommentCreated() {
    if (!postID) {
      return;
    }

    try {
      const refreshedComments =
        await api.listComments(
          Number(postID)
        );

      setComments(refreshedComments);
    } catch (error) {
      setError((error as Error).message);
    }
  }

  if (error) {
    return (
      <Container
        maxWidth="md"
        sx={{ py: 4 }}
      >
        <Alert severity="error">
          {error}
        </Alert>
      </Container>
    );
  }

  if (!post) {
    return (
      <Container
        maxWidth="md"
        sx={{ py: 4 }}
      >
        <Typography>
          Loading post...
        </Typography>
      </Container>
    );
  }

  return (
    <Container
      maxWidth="md"
      sx={{ py: 4 }}
    >
      <Stack spacing={3}>
        <Button
          component={Link}
          to={`/topics/${post.topicId}`}
          sx={{ alignSelf: "flex-start" }}
        >
          Back to topic
        </Button>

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
              {post.title}
            </Typography>

            <Typography sx={{ mt: 2 }}>
              {post.content}
            </Typography>

            <Typography
              variant="caption"
              color="text.secondary"
              sx={{
                display: "block",
                mt: 2,
              }}
            >
              Posted by {post.author}
            </Typography>
          </CardContent>
        </Card>

        <Typography variant="h4">
          Comments
        </Typography>

        {isLoggedIn && postID && (
          <CreateCommentForm
            postID={Number(postID)}
            onCreated={handleCommentCreated}
          />
        )}

        {comments.map((comment) => (
            <CommentCard
                key={comment.id}
                comment={comment}
            />
        ))}

        {comments.length === 0 && (
          <Typography>
            No comments yet
          </Typography>
        )}
      </Stack>
    </Container>
  );
}

export default PostPage;