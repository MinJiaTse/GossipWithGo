import type {
  AuthResponse,
  Post,
  Topic,
  Comment
} from "./types";

//API url from Go
const API_URL = import.meta.env.VITE_API_URL;

//used to send HTTP requests to Go backend
async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = localStorage.getItem("token");

  const headers = new Headers(options.headers);
  headers.set("Content-Type", "application/json");

  //verifies that there is a JWT (used for auth)
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  //send request to Go
  const response = await fetch(`${API_URL}${path}`, {
    ...options,
    headers,
  });

  const data =
    response.status === 204
      ? null
      : await response.json();

  //check for errors
  if (!response.ok) {
    throw new Error(data?.error ?? "Request failed");
  }

  return data as T;
}

export const api = {
  //TOPICS-related
  getTopic: (topicID: number) => {
    return request<Topic>(
      `/topics/${topicID}`
    );
  },
  listTopics: () => {
    return request<Topic[]>("/topics");
  },

  createTopic: (
    name: string,
    description: string
  ) => {
    return request<Topic>("/topics", {
      method: "POST",
      body: JSON.stringify({
        name,
        description,
      }),
    });
  },

  //POSTS-related
  getPost: (topicID: number, postID: number) => {
    return request<Topic>(
      `/topics/${topicID}/posts/${postID}`
    );
  },
  listPosts: (topicID: number) => {
    return request<Post[]>(
      `/topics/${topicID}/posts`
    );
  },

  createPost: (
    topicID: number,
    title: string,
    content: string
  ) => {
    return request<Post>(`/topics/${topicID}/posts`, {
      method: "POST",
      body: JSON.stringify({
        title,
        content,
      }),
    });
  },

  //COMMENT-related
  //get post based on postid
  getPostForComments: (postID: number) => {
    return request<Post>(
      `/posts/${postID}`
    );
  },
  listComments: (postID: number) => {
    return request<Comment[]>(
      `/posts/${postID}/comments`
    );
  },

  createComment: (
    postID: number,
    content: string
  ) => {
    return request<Comment>(
      `/posts/${postID}/comments`,
      {
        method: "POST",
        body: JSON.stringify({
          content,
        }),
      }
    );
  },

  //AUTH-related
  register: (
    username: string,
    password: string
  ) => {
    return request<AuthResponse>("/auth/register", {
      method: "POST",
      body: JSON.stringify({
        username,
        password,
      }),
    });
  },

  login: (
    username: string,
    password: string
  ) => {
    return request<AuthResponse>("/auth/login", {
      method: "POST",
      body: JSON.stringify({
        username,
        password,
      }),
    });
  },
};