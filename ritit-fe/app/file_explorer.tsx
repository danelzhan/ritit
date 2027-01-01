"use client";

import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { getFiles } from "./api";
import type { FileEntry } from "./models";

export function FileExplorer({ userUuid }: { userUuid: string }) {
  const [files, setFiles] = useState<FileEntry[]>([]);

  useEffect(() => {
    getFiles(userUuid).then(setFiles);
  }, [userUuid]);

  return (
    <ul>
      {files.map((file) => (
        <li key={file.uuid}>
          <Link to={`/editor/${encodeURIComponent(file.uuid)}`}>
            {file.title ?? file.uuid}
          </Link>
          {file.content && <div>{file.content}</div>}
        </li>
      ))}
    </ul>
  );
}
