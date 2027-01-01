"use client";

import { BrowserRouter, Navigate, Route, Routes, useParams } from "react-router-dom";
import { Editor } from "./editor";
import { FileExplorer } from "./file_explorer";

const defaultUserUuid = "ff4ed976-34b3-42c9-82b6-ca6f9e43d44f";

function ExplorerRoute() {
  const { userUuid } = useParams();
  return userUuid && <FileExplorer key={userUuid} userUuid={userUuid} />;
}

function EditorRoute() {
  const { fileUuid } = useParams();
  return fileUuid && <Editor key={fileUuid} fileUuid={fileUuid} />;
}

export default function AppRouter() {
  return (
    <BrowserRouter>
      <Routes>
        <Route
          path="/"
          element={<Navigate to={`/explorer/${defaultUserUuid}`} replace />}
        />
        <Route path="/explorer/:userUuid" element={<ExplorerRoute />} />
        <Route path="/editor/:fileUuid" element={<EditorRoute />} />
      </Routes>
    </BrowserRouter>
  );
}
