import {
  Card,
  CardContent,
  Typography,
} from "@mui/material";

import { Link } from "react-router-dom";

import type { Comment } from "../../types";

type CommentCardProps = {
  comment: Comment;
};

//used to format date for comment creation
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

function CommentCard({
  comment,
}: CommentCardProps) {
  
  return (
    <Card
      sx={{
        color: "inherit",
        textDecoration: "none",
        cursor: "pointer",
        "&:hover": {
          boxShadow: 4,
        },
      }}
    >
      <CardContent>
        <Typography>
          {comment.content}
        </Typography>

        <Typography variant="caption" sx={{ display: "block", mt: 2, color: "#5b4b8a", fontWeight: 500,}}>
          {comment.author} ~ {formatDate(comment.createdAt)}
        </Typography>
        
      </CardContent>
    </Card>
  );
}

export default CommentCard;