const DEFAULT_BASE_URL = 'http://localhost:8080'

function buildUrl(baseUrl, path, query) {
  const url = new URL(path, baseUrl.endsWith('/') ? baseUrl : `${baseUrl}/`)

  if (query) {
    Object.entries(query).forEach(([key, value]) => {
      if (value !== undefined && value !== null && value !== '') {
        url.searchParams.set(key, value)
      }
    })
  }

  return url.toString()
}

export function createApiClient(baseUrl, getToken) {
  async function request(path, options = {}) {
    const { query, auth = false, body, headers, parse = 'json', ...rest } = options
    const token = getToken()
    const finalHeaders = {
      ...(auth && token ? { Authorization: `Bearer ${token}` } : {}),
      ...headers,
    }

    if (body) {
      finalHeaders['Content-Type'] = 'application/json'
    }

    const response = await fetch(buildUrl(baseUrl || DEFAULT_BASE_URL, path, query), {
      ...rest,
      headers: finalHeaders,
      body: body ? JSON.stringify(body) : undefined,
    })

    if (!response.ok) {
      let message = `Request failed with status ${response.status}`
      try {
        const errorBody = await response.json()
        message = errorBody.error || message
      } catch {
        // noop
      }
      throw new Error(message)
    }

    if (parse === 'blob') {
      return response.blob()
    }

    if (response.status === 204) {
      return null
    }

    const text = await response.text()
    return text ? JSON.parse(text) : null
  }

  return {
    getCategories: () => request('/categories'),
    createCategory: (body) => request('/categories', { method: 'POST', auth: true, body }),
    getCourses: (query) => request('/courses', { query }),
    getCourseStructure: (courseId, auth) =>
      request('/courses/structure', { query: { id: courseId }, auth }),
    register: (body) => request('/register', { method: 'POST', body }),
    login: (body) => request('/login', { method: 'POST', body }),
    forgotPassword: (email) => request('/forgot-password', { query: { email } }),
    resetPassword: (body) => request('/reset-password', { method: 'POST', body }),
    getMe: () => request('/me', { auth: true }),
    updateMe: (body) => request('/me', { method: 'PATCH', auth: true, body }),
    deleteMe: (body) => request('/me', { method: 'DELETE', auth: true, body }),
    getUser: (id) => request('/users', { query: { id } }),
    enrollCourse: (id) => request('/courses/enroll', { method: 'POST', auth: true, query: { id } }),
    getMyCourses: () => request('/me/courses', { auth: true }),
    getCreatedCourses: () => request('/me/created-courses', { auth: true }),
    getLesson: (id) => request('/lessons', { auth: true, query: { id } }),
    completeLesson: (id) => request('/lessons', { method: 'POST', auth: true, query: { id } }),
    exportReport: () => request('/me/reports/export', { auth: true, parse: 'blob' }),
    createCourse: (body) => request('/courses', { method: 'POST', auth: true, body }),
    updateCourse: (id, body) => request('/courses', { method: 'PATCH', auth: true, query: { id }, body }),
    deleteCourse: (id) => request('/courses', { method: 'DELETE', auth: true, query: { id } }),
    createModule: (courseId, body) =>
      request('/modules', { method: 'POST', auth: true, query: { course_id: courseId }, body }),
    updateModule: (id, body) => request('/modules', { method: 'PATCH', auth: true, query: { id }, body }),
    deleteModule: (id) => request('/modules', { method: 'DELETE', auth: true, query: { id } }),
    createLesson: (moduleId, body) =>
      request('/modules/lessons', { method: 'POST', auth: true, query: { module_id: moduleId }, body }),
    updateLesson: (id, body) => request('/lessons', { method: 'PATCH', auth: true, query: { id }, body }),
    deleteLesson: (id) => request('/lessons', { method: 'DELETE', auth: true, query: { id } }),
  }
}

export { DEFAULT_BASE_URL }
