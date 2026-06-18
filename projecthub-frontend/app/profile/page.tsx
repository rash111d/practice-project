export default function ProfilePage() {
  return (
    <main className="min-h-screen bg-slate-950 text-white">

      <div className="max-w-4xl mx-auto p-6">

        <div className="bg-slate-900 rounded-2xl p-8">

          <div className="flex items-center gap-6">

            <div className="w-24 h-24 rounded-full bg-blue-600" />

            <div>

              <h1 className="text-3xl font-bold">
                Rashid Shinibaev
              </h1>

              <p className="text-slate-400">
                IT Step College
              </p>

            </div>

          </div>

          <div className="mt-8">

            <h2 className="text-xl font-bold mb-3">
              Skills
            </h2>

            <div className="flex gap-3">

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

        </div>

      </div>

    </main>
  )
}