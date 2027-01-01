import type { FileEntry, User } from "./models";

const apiUrl = "http://localhost:8080";

export async function getFiles(userUuid: string): Promise<FileEntry[]> {
  try {
    const response = await fetch(`${apiUrl}/users/${encodeURIComponent(userUuid)}`);
    if (!response.ok) {
      throw new Error("HTTP Error");
    }

    const user: User = await response.json();
    return (user.files ?? []).map((uuid) => ({ uuid }));
  } catch {
    console.error("Failed fetch");
  }

  return [
    {
      uuid: "3",
      title: "Hello World",
      content: "I love phonk chess",
    },
  ];
}
