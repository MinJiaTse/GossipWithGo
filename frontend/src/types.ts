export type User = {
  id: number;
  username: string;
};

export type Topic = {
  id: number;
  name: string;
  description: string;
  createdBy: number;
};

export type Post = {
  id: number;
  topicId: number;
  title: string;
  content: string;
  authorId: number;
  author: string;
  createdAt: string;
};

export type Comment = {
  id: number;
  postId: number;
  content: string;
  authorId: number;
  author: string;
  createdAt: string;
};

export type AuthResponse = {
  token: string;
  user: User;
};