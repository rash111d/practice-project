export default function Home() {
  return (
    <main className="min-h-screen bg-slate-950 text-white">
      <nav className="border-b border-slate-800 p-4 flex justify-between">
        <h1 className="text-2xl font-bold">EduMatch</h1>

        <button className="bg-blue-600 px-4 py-2 rounded-lg">
          Create Project
        </button>
      </nav>

      <div className="max-w-7xl mx-auto p-6">

        <h2 className="text-3xl font-bold mb-6">
          Recommended Projects
        </h2>

        <div className="grid md:grid-cols-3 gap-4">

          <div className="bg-slate-900 p-5 rounded-xl">
            <h3 className="text-xl font-bold mb-2">
              EduMatch
            </h3>

            <p className="text-slate-400">
              Platform for finding teammates
            </p>
          </div>

          <div className="bg-slate-900 p-5 rounded-xl">
            <h3 className="text-xl font-bold mb-2">
              Hackathon Team
            </h3>

            <p className="text-slate-400">
              Looking for React Developer
            </p>
          </div>

          <div className="bg-slate-900 p-5 rounded-xl">
            <h3 className="text-xl font-bold mb-2">
              Mobile App
            </h3>

            <p className="text-slate-400">
              Flutter + Firebase project
            </p>
          </div>

        </div>

      </div>
    </main>
  )
}