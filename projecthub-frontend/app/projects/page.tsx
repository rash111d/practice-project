"use client";

import { useEffect, useState } from "react";

interface Project {
  ID: number;
  Title: string;
  Description: string;
  Deadline: string;
}

export default function ProjectsPage() {
  const [projects, setProjects] = useState<Project[]>([]);

  useEffect(() => {
    fetch("http://localhost:8080/api/projects", {
      headers: {
        Authorization:
          "Bearer " + localStorage.getItem("token"),
      },
    })
      .then((res) => res.json())
      .then((data) => setProjects(data));
  }, []);

  return (
    <main className="min-h-screen bg-slate-950 text-white">

      <nav className="border-b border-slate-800 p-5 flex justify-between">
        <h1 className="text-2xl font-bold">
          EduMatch
        </h1>
      </nav>

      <div className="max-w-7xl mx-auto p-6">

        <h1 className="text-4xl font-bold mb-8">
          Projects
        </h1>

        <div className="grid md:grid-cols-3 gap-6">

          {projects.map((project) => (
            <div
              key={project.ID}
              className="bg-slate-900 p-5 rounded-2xl"
            >
              <h2 className="text-xl font-bold mb-2">
                {project.Title}
              </h2>

              <p className="text-slate-400 mb-4">
                {project.Description}
              </p>

              <p className="text-sm text-slate-500">
                Deadline: {project.Deadline}
              </p>
            </div>
          ))}

        </div>

      </div>

    </main>
  );
}