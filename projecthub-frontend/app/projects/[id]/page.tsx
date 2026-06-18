export default function ProjectPage() {
  return (
    <main className="min-h-screen bg-slate-950 text-white">

      <nav className="border-b border-slate-800 p-5 flex justify-between">

        <h1 className="text-2xl font-bold">
          EduMatch
        </h1>

        <button className="bg-blue-600 px-4 py-2 rounded-xl">
          Apply
        </button>

      </nav>

      <div className="max-w-6xl mx-auto p-6">

        <div className="bg-slate-900 rounded-2xl p-8 mb-6">

          <h1 className="text-4xl font-bold mb-4">
            EduMatch
          </h1>

          <p className="text-slate-400 text-lg">
            Platform for students to find teammates,
            join projects and communicate together.
          </p>

          <div className="flex gap-3 mt-6">

            <span className="bg-slate-800 px-4 py-2 rounded-xl">
              React
            </span>

            <span className="bg-slate-800 px-4 py-2 rounded-xl">
              Go
            </span>

            <span className="bg-slate-800 px-4 py-2 rounded-xl">
              PostgreSQL
            </span>

          </div>

        </div>

        <div className="grid md:grid-cols-2 gap-6">

          <div className="bg-slate-900 rounded-2xl p-6">

            <h2 className="text-2xl font-bold mb-4">
              Team Members
            </h2>

            <div className="space-y-3">

              <div className="bg-slate-800 p-4 rounded-xl">
                Rashid Shinibaev
              </div>

              <div className="bg-slate-800 p-4 rounded-xl">
                Ivan Petrov
              </div>

              <div className="bg-slate-800 p-4 rounded-xl">
                Aigerim Nur
              </div>

            </div>

          </div>

          <div className="bg-slate-900 rounded-2xl p-6">

            <h2 className="text-2xl font-bold mb-4">
              Project Info
            </h2>

            <div className="space-y-4">

              <div>
                <p className="text-slate-400">
                  Deadline
                </p>

                <p>
                  01 July 2026
                </p>
              </div>

              <div>
                <p className="text-slate-400">
                  Status
                </p>

                <p>
                  Recruiting
                </p>
              </div>

              <div>
                <p className="text-slate-400">
                  Required Skills
                </p>

                <p>
                  React, Go, PostgreSQL
                </p>
              </div>

            </div>

          </div>

        </div>

      </div>

    </main>
  )
}