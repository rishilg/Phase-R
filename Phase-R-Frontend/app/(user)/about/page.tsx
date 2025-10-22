export default function AboutPage() {
  return (
    <div className="min-h-screen flex flex-col bg-[#0B0E1D] text-white">
      {/* Main Content */}
      <main className="flex-grow w-full max-w-4xl mx-auto px-6 pt-32 pb-20 text-center">
        <h1 className="text-4xl sm:text-5xl font-extrabold mb-6 tracking-tight">
          About <span className="text-orange-400">Phase–R</span>
        </h1>
        <p className="text-lg sm:text-xl text-gray-300 max-w-2xl mx-auto">
          At <span className="font-semibold text-white">Phase–R</span>, we're building a connected, intelligent health ecosystem
          that empowers individuals through personalized fitness, mental well-being, and social support. 
          Our platform combines science-backed tools and community-driven features to help you achieve sustainable transformation.
        </p>
      </main>

      {/* Footer */}
      <footer className="bg-[#0B0E1D] border-t border-gray-700 px-6 py-10">
        <div className="max-w-7xl mx-auto grid grid-cols-1 md:grid-cols-5 gap-8">

          {/* Logo + Newsletter */}
          <div className="md:col-span-2 space-y-4">
            <div className="flex items-center space-x-3">
              <img src="/logo.png" alt="Logo" className="h-10 w-10 object-contain" />
              <h1 className="text-xl font-bold">Phase–R</h1>
            </div>
            <p className="font-bold text-lg">Subscribe to our newsletter</p>
            <p className="text-gray-400 text-sm">
              Get product updates, company news and more
            </p>

            <div className="flex mt-2">
              <input
                type="email"
                placeholder="Enter your email"
                className="p-2 w-full rounded-l-md bg-[#1c2331] text-white border border-gray-600 focus:outline-none"
              />
              <button className="bg-orange-400 hover:bg-orange-500 text-white px-4 rounded-r-md font-semibold">
                Subscribe
              </button>
            </div>
          </div>

          {/* Product Links */}
          <div>
            <h2 className="font-bold mb-3">Product</h2>
            <ul className="space-y-2 text-gray-400 text-sm">
              <li>Features</li>
              <li>Pricing</li>
              <li>Platform</li>
            </ul>
          </div>

          {/* Company Links */}
          <div>
            <h2 className="font-bold mb-3">Company</h2>
            <ul className="space-y-2 text-gray-400 text-sm">
              <li>About Us</li>
              <li>Team</li>
              <li>Customer Stories</li>
            </ul>
          </div>

          {/* Resources Links */}
          <div>
            <h2 className="font-bold mb-3">Resources</h2>
            <ul className="space-y-2 text-gray-400 text-sm">
              <li>Support</li>
              <li>Documentation</li>
              <li>Blog</li>
            </ul>
          </div>
        </div>

        <div className="text-center text-gray-500 text-sm border-t border-gray-800 mt-10 pt-4">
          © 2023 Phase–R. All rights reserved.
        </div>
      </footer>
    </div>
  );
}
