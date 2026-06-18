export default function ChatPage() {
  return (
    <main className="min-h-screen bg-slate-950 text-white">

      <nav className="border-b border-slate-800 p-5">
        <h1 className="text-2xl font-bold">
          Project Chat
        </h1>
      </nav>

      <div className="max-w-5xl mx-auto p-6">

        <div className="bg-slate-900 rounded-2xl p-6 h-[600px] flex flex-col">

          <div className="flex-1 overflow-y-auto space-y-4">

            <div className="bg-slate-800 p-4 rounded-xl max-w-md">
              Hello team 👋
            </div>

            <div className="bg-blue-600 p-4 rounded-xl max-w-md ml-auto">
              Hi, let's start project
            </div>

            <div className="bg-slate-800 p-4 rounded-xl max-w-md">
              We need frontend developer
            </div>

          </div>

          <div className="flex gap-3 mt-4">

            <input
              placeholder="Type message..."
              className="flex-1 p-4 rounded-xl bg-slate-800"
            />

            <button className="bg-blue-600 px-6 rounded-xl">
              Send
            </button>

          </div>

        </div>

      </div>

    </main>
  )
}