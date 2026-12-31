//making topic cards clickable

import {
  Card,
  CardContent,
  Typography,
} from "@mui/material";
import { Link } from "react-router-dom";

import type { Topic } from "../../types";

type TopicCardProps = {
  topic: Topic;
};

function TopicCard({ topic }: TopicCardProps) {
  return (
    //go to the desired topic thread
    <Card
      component={Link}
      to={`/topics/${topic.id}`}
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
          {topic.name}
        </Typography>

        <Typography color="text.secondary">
          {topic.description}
        </Typography>
      </CardContent>
    </Card>
  );
}

export default TopicCard;