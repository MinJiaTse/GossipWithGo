//making topic cards clickable

import {
  Card,
  CardContent,
  Typography,
} from "@mui/material";
import { Link } from "react-router-dom";

import type { Post } from "../../types";

type PostCardProps = {
  post: Post;
};

//used to format date for post creation
export function formatDate(
  dateString: string
): string {
  return new Date(dateString).toLocaleString(
    undefined,
    {
      dateStyle: "medium",
      timeStyle: "short",
      hour12: true
    }
  );
}

function PostCard({ post }: PostCardProps) {
  return (
    //go to the desired topic thread
    <Card
      component={Link}
      to={`/topics/${post.topicId}/posts/${post.id}`}
      sx={{
        color: "inherit",
        textDecoration: "none",
        cursor: "pointer",
        "&:hover": {
          boxShadow: 5,
        },
      }}
    >
      <CardContent>
        <Typography variant="h5">
          {post.title}
        </Typography>

        <Typography color="text.secondary">
          {post.content}
        </Typography>
        <Typography variant="caption" sx={{ display: "block", mt: 2, color: "primary.main", fontWeight: 500,}}>
        {post.author} ~ {formatDate(post.createdAt)}
        </Typography>
      </CardContent>
    </Card>
  );
}

export default PostCard;