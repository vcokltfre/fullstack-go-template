const url = new URL(window.location.href);
const isDev = url.port === "5173";

const baseUrl = isDev ? "http://localhost:8080/api" : `${window.location.protocol}//${window.location.host}/api`;

const request = async (path: string, options?: RequestInit): Promise<Response> => {
  return await fetch(`${baseUrl}${path}`, {
    ...options,
    credentials: "include",
  });
};
