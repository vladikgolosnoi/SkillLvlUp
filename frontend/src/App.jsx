import { useCallback, useEffect, useMemo, useState } from 'react'
import './App.css'
import { DEFAULT_BASE_URL, createApiClient } from './api'

const coverFallback =
  'https://images.unsplash.com/photo-1516321318423-f06f85e504b3?auto=format&fit=crop&w=1200&q=80'

const heroImage =
  'https://images.unsplash.com/photo-1522202176988-66273c2fd55f?auto=format&fit=crop&w=1400&q=80'

const complexityOptions = [
  { value: '', label: 'Все уровни' },
  { value: 'beginner', label: 'Начальный' },
  { value: 'intermediate', label: 'Средний' },
  { value: 'advanced', label: 'Продвинутый' },
]

const studioComplexityOptions = ['beginner', 'intermediate', 'advanced']

const defaultRegister = {
  email: '',
  password: '',
  name: '',
  avatar_url: '',
  preferences: '',
  secret_question: '',
  secret_answer: '',
}

const defaultLogin = { email: '', password: '' }
const defaultReset = { email: '', secret_answer: '', new_password: '' }
const defaultProfile = { name: '', avatar_url: '', preferences: '' }
const defaultCourse = {
  category_id: '',
  title: '',
  description: '',
  complexity: 'beginner',
  cover_url: '',
}
const defaultCategory = { name: '', description: '' }
const defaultModule = { title: '', order_index: 1 }
const defaultLesson = { title: '', content_text: '', order_index: 1 }
const defaultModuleEdit = { title: '', order_index: 1 }
const defaultLessonEdit = { title: '', content_text: '', order_index: 1 }

function Icon({ name }) {
  const icons = {
    spark: <path d="M12 2l2.2 5.8L20 10l-5.8 2.2L12 18l-2.2-5.8L4 10l5.8-2.2L12 2Z" />,
    home: (
      <>
        <path d="M3 11.5 12 4l9 7.5" />
        <path d="M5.5 10.5V20h13V10.5" />
      </>
    ),
    search: <path d="M11.5 19a7.5 7.5 0 1 1 5.303-2.197L22 22" />,
    user: (
      <>
        <path d="M12 13a4 4 0 1 0-4-4 4 4 0 0 0 4 4Z" />
        <path d="M4 21a8 8 0 0 1 16 0" />
      </>
    ),
    book: (
      <>
        <path d="M4 5.5A2.5 2.5 0 0 1 6.5 3H20v17H6.5A2.5 2.5 0 0 0 4 22Z" />
        <path d="M8 7h8M8 11h8" />
      </>
    ),
    plus: (
      <>
        <path d="M12 5v14" />
        <path d="M5 12h14" />
      </>
    ),
    edit: (
      <>
        <path d="m4 20 4.5-1 9.2-9.2a2.1 2.1 0 0 0-3-3L5.5 16 4 20Z" />
        <path d="m13.5 7.5 3 3" />
      </>
    ),
    trash: (
      <>
        <path d="M5 7h14" />
        <path d="M9 7V4h6v3" />
        <path d="M8 7v13h8V7" />
      </>
    ),
    download: (
      <>
        <path d="M12 3v11" />
        <path d="m7 10 5 5 5-5" />
        <path d="M5 21h14" />
      </>
    ),
    logout: (
      <>
        <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
        <path d="m16 17 5-5-5-5" />
        <path d="M21 12H9" />
      </>
    ),
    check: <path d="m5 12 4.2 4.2L19 6.5" />,
    arrowRight: (
      <>
        <path d="M5 12h14" />
        <path d="m13 5 7 7-7 7" />
      </>
    ),
    chart: (
      <>
        <path d="M5 19V9" />
        <path d="M12 19V5" />
        <path d="M19 19v-7" />
      </>
    ),
    grid: (
      <>
        <path d="M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z" />
      </>
    ),
    settings: (
      <>
        <path d="M12 8.8A3.2 3.2 0 1 0 12 15.2A3.2 3.2 0 1 0 12 8.8Z" />
        <path d="M3 12h2.2m13.6 0H21M12 3v2.2m0 13.6V21M5.6 5.6l1.6 1.6m9.6 9.6 1.6 1.6M18.4 5.6l-1.6 1.6m-9.6 9.6-1.6 1.6" />
      </>
    ),
  }

  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      {icons[name]}
    </svg>
  )
}

function asList(value) {
  return value
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean)
}

function formatDate(value) {
  if (!value) return 'Нет даты'
  return new Intl.DateTimeFormat('ru-RU', { dateStyle: 'medium' }).format(new Date(value))
}

function normalizeCourseCover(course) {
  return course.cover_url || coverFallback
}

function markdownToHtml(text) {
  if (!text) return '<p>Содержимое урока пока не добавлено.</p>'

  return text
    .replace(/\\n/g, '\n')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/^### (.*)$/gm, '<h3>$1</h3>')
    .replace(/^## (.*)$/gm, '<h2>$1</h2>')
    .replace(/^# (.*)$/gm, '<h1>$1</h1>')
    .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
    .replace(/\*(.*?)\*/g, '<em>$1</em>')
    .replace(/`(.*?)`/g, '<code>$1</code>')
    .replace(/^- (.*)$/gm, '<li>$1</li>')
    .replace(/(<li>.*<\/li>)/gs, '<ul>$1</ul>')
    .replace(/\n\n/g, '</p><p>')
    .replace(/\n/g, '<br />')
    .replace(/^/, '<p>')
    .replace(/$/, '</p>')
}

function pathFromHash() {
  const hash = window.location.hash.replace(/^#/, '')
  return hash || '/'
}

function navigate(path) {
  window.location.hash = path
}

function StatCard({ label, value, accent }) {
  return (
    <article className={`stat-card accent-${accent}`}>
      <small>{label}</small>
      <strong>{value}</strong>
    </article>
  )
}

function SectionHeading({ eyebrow, title, body, actions }) {
  return (
    <header className="section-heading">
      <div>
        <p className="eyebrow">{eyebrow}</p>
        <h2>{title}</h2>
        {body ? <p className="section-body">{body}</p> : null}
      </div>
      {actions ? <div className="section-actions">{actions}</div> : null}
    </header>
  )
}

function App() {
  const [route, setRoute] = useState(pathFromHash())
  const [baseUrl] = useState(localStorage.getItem('skilllvlup-base-url') || DEFAULT_BASE_URL)
  const [token, setToken] = useState(localStorage.getItem('skilllvlup-token') || '')
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const [categories, setCategories] = useState([])
  const [courses, setCourses] = useState([])
  const [selectedCourse, setSelectedCourse] = useState(null)
  const [courseStructure, setCourseStructure] = useState(null)
  const [selectedLesson, setSelectedLesson] = useState(null)
  const [myCourses, setMyCourses] = useState([])
  const [createdCourses, setCreatedCourses] = useState([])
  const [profile, setProfile] = useState(null)
  const [publicAuthor, setPublicAuthor] = useState(null)

  const [filters, setFilters] = useState({ category_id: '', complexity: '', search: '' })
  const [authMode, setAuthMode] = useState('login')
  const [registerForm, setRegisterForm] = useState(defaultRegister)
  const [loginForm, setLoginForm] = useState(defaultLogin)
  const [resetForm, setResetForm] = useState(defaultReset)
  const [profileForm, setProfileForm] = useState(defaultProfile)
  const [courseForm, setCourseForm] = useState(defaultCourse)
  const [editingCourseId, setEditingCourseId] = useState(null)
  const [categoryForm, setCategoryForm] = useState(defaultCategory)
  const [moduleDrafts, setModuleDrafts] = useState({})
  const [lessonDrafts, setLessonDrafts] = useState({})
  const [editingModuleId, setEditingModuleId] = useState(null)
  const [editingLessonId, setEditingLessonId] = useState(null)
  const [moduleEditDrafts, setModuleEditDrafts] = useState({})
  const [lessonEditDrafts, setLessonEditDrafts] = useState({})

  const api = useMemo(() => createApiClient(baseUrl, () => token), [baseUrl, token])

  const filteredCourses = useMemo(() => {
    const query = filters.search.trim().toLowerCase()
    if (!query) return courses
    return courses.filter((course) => {
      return (
        course.title.toLowerCase().includes(query) ||
        course.description.toLowerCase().includes(query) ||
        course.complexity.toLowerCase().includes(query)
      )
    })
  }, [courses, filters.search])

  const navItems = [
    { path: '/', label: 'Главная', icon: 'home' },
    { path: '/catalog', label: 'Каталог', icon: 'search' },
    token && { path: '/learn', label: 'Обучение', icon: 'book' },
    token && { path: '/studio', label: 'Студия', icon: 'grid' },
    token && { path: '/profile', label: 'Профиль', icon: 'settings' },
    !token && { path: '/auth', label: 'Вход', icon: 'user' },
  ].filter(Boolean)

  useEffect(() => {
    function onHashChange() {
      setRoute(pathFromHash())
    }

    window.addEventListener('hashchange', onHashChange)
    return () => window.removeEventListener('hashchange', onHashChange)
  }, [])

  useEffect(() => {
    localStorage.setItem('skilllvlup-base-url', baseUrl)
  }, [baseUrl])

  useEffect(() => {
    if (token) {
      localStorage.setItem('skilllvlup-token', token)
    } else {
      localStorage.removeItem('skilllvlup-token')
    }
  }, [token])

  const runTask = useCallback(async (task, successMessage) => {
    setLoading(true)
    setError('')
    setMessage('')

    try {
      await task()
      if (successMessage) setMessage(successMessage)
    } catch (taskError) {
      setError(taskError.message)
    } finally {
      setLoading(false)
    }
  }, [])

  const loadCatalog = useCallback(async () => {
    await runTask(async () => {
      const [categoriesData, coursesData] = await Promise.all([api.getCategories(), api.getCourses({})])
      setCategories(categoriesData || [])
      setCourses(coursesData || [])
      setSelectedCourse(prev => {
        if (!prev && coursesData[0]) {
          return coursesData[0]
        }
        return prev
      })
    })
  }, [api, runTask])

  const loadCourses = useCallback(async () => {
    await runTask(async () => {
      const coursesData = await api.getCourses({
        category_id: filters.category_id || undefined,
        complexity: filters.complexity || undefined,
      })
      setCourses(coursesData || [])
      setSelectedCourse(prev => {
        if (prev) {
          const updated = coursesData.find((course) => course.id === prev.id)
          // If the course still exists in the filtered list, keep it (update data).
          // Otherwise, select the first available course in the new list, or null.
          return updated || coursesData[0] || null
        }
        return prev
      })
    })
  }, [api, filters.category_id, filters.complexity, runTask])

  const hydratePrivateData = useCallback(async () => {
    await runTask(async () => {
      const [me, mine, created] = await Promise.all([api.getMe(), api.getMyCourses(), api.getCreatedCourses()])
      setProfile(me)
      setProfileForm({
        name: me.name || '',
        avatar_url: me.avatar_url || '',
        preferences: (me.preferences || []).join(', '),
      })
      setMyCourses(mine || [])
      setCreatedCourses(created || [])
    })
  }, [api, runTask])

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void loadCatalog()
  }, [loadCatalog])

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void loadCourses()
  }, [loadCourses])

  useEffect(() => {
    if (token) {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      void hydratePrivateData()
    }
  }, [token, hydratePrivateData])

  async function handleRegister(event) {
    event.preventDefault()
    await runTask(async () => {
      await api.register({
        ...registerForm,
        preferences: asList(registerForm.preferences),
      })
      const loginResponse = await api.login({
        email: registerForm.email,
        password: registerForm.password,
      })
      setToken(loginResponse.token)
      setRegisterForm(defaultRegister)
      setAuthMode('login')
      navigate('/profile')
    }, 'Аккаунт создан, вход выполнен.')
  }

  async function handleLogin(event) {
    event.preventDefault()
    await runTask(async () => {
      const response = await api.login(loginForm)
      setToken(response.token)
      setLoginForm(defaultLogin)
      navigate('/profile')
    }, 'С возвращением.')
  }

  async function handleLoadSecretQuestion() {
    await runTask(async () => {
      const response = await api.forgotPassword(resetForm.email)
      setMessage(`Secret question: ${response.secret_question}`)
    })
  }

  async function handleResetPassword(event) {
    event.preventDefault()
    await runTask(async () => {
      await api.resetPassword(resetForm)
      setResetForm(defaultReset)
      setAuthMode('login')
    }, 'Пароль обновлен. Теперь можно войти.')
  }

  async function handleSelectCourse(course) {
    setSelectedCourse(course)
    await runTask(async () => {
      const [structure, author] = await Promise.all([
        api.getCourseStructure(course.id, Boolean(token)),
        api.getUser(course.author_id).catch(() => null),
      ])
      setCourseStructure(structure)
      setPublicAuthor(author)
      if (structure.modules?.[0]?.lessons?.[0] && token) {
        const firstLesson = await api.getLesson(structure.modules[0].lessons[0].id)
        setSelectedLesson(firstLesson)
      } else {
        setSelectedLesson(null)
      }
    })
  }

  async function handleOpenLesson(lessonId) {
    await runTask(async () => {
      const lesson = await api.getLesson(lessonId)
      setSelectedLesson(lesson)
      navigate('/learn')
    })
  }

  async function handleCompleteLesson() {
    if (!selectedLesson || !selectedCourse) return
    await runTask(async () => {
      await api.completeLesson(selectedLesson.id)
      const [lesson, structure, mine] = await Promise.all([
        api.getLesson(selectedLesson.id),
        api.getCourseStructure(selectedCourse.id, true),
        api.getMyCourses(),
      ])
      setSelectedLesson({ ...lesson, is_completed: true })
      setCourseStructure(structure)
      setMyCourses(mine || [])
    }, 'Урок отмечен как завершенный.')
  }

  async function handleEnroll() {
    if (!selectedCourse) return
    await runTask(async () => {
      await api.enrollCourse(selectedCourse.id)
      const mine = await api.getMyCourses()
      setMyCourses(mine || [])
      navigate('/learn')
    }, 'Вы записались на курс.')
  }

  async function handleExportReport() {
    await runTask(async () => {
      const blob = await api.exportReport()
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = 'skilllvlup_report.xlsx'
      link.click()
      URL.revokeObjectURL(url)
    }, 'Отчет выгружен.')
  }

  async function handleProfileSave(event) {
    event.preventDefault()
    await runTask(async () => {
      await api.updateMe({
        name: profileForm.name,
        avatar_url: profileForm.avatar_url,
        preferences: asList(profileForm.preferences),
      })
      const me = await api.getMe()
      setProfile(me)
    }, 'Профиль сохранен.')
  }

  async function handleDeleteProfile() {
    const secretAnswer = window.prompt('Введите секретный ответ для удаления профиля')
    if (!secretAnswer) return
    await runTask(async () => {
      await api.deleteMe({ secret_answer: secretAnswer })
      setToken('')
      setSelectedLesson(null)
      setCourseStructure(null)
      setProfile(null)
      setMyCourses([])
      setCreatedCourses([])
      navigate('/auth')
    }, 'Профиль удален.')
  }

  function handleLogout() {
    setToken('')
    setProfile(null)
    setMyCourses([])
    setCreatedCourses([])
    setSelectedLesson(null)
    setCourseStructure(null)
    setPublicAuthor(null)
    setMessage('Вы вышли из аккаунта.')
    setError('')
    navigate('/auth')
  }

  async function handleCreateOrUpdateCourse(event) {
    event.preventDefault()
    await runTask(async () => {
      const body = {
        category_id: Number(courseForm.category_id),
        title: courseForm.title,
        description: courseForm.description,
        complexity: courseForm.complexity,
        cover_url: courseForm.cover_url,
      }

      if (editingCourseId) {
        await api.updateCourse(editingCourseId, body)
      } else {
        await api.createCourse(body)
      }

      const [catalogCourses, ownCourses] = await Promise.all([
        api.getCourses({
          category_id: filters.category_id || undefined,
          complexity: filters.complexity || undefined,
        }),
        api.getCreatedCourses(),
      ])
      setCourses(catalogCourses)
      setCreatedCourses(ownCourses)
      setCourseForm(defaultCourse)
      setEditingCourseId(null)
    }, editingCourseId ? 'Курс обновлен.' : 'Курс создан.')
  }

  async function handleDeleteCourse(courseId) {
    await runTask(async () => {
      await api.deleteCourse(courseId)
      const [catalogCourses, ownCourses] = await Promise.all([api.getCourses({}), api.getCreatedCourses()])
      setCourses(catalogCourses)
      setCreatedCourses(ownCourses)
      if (selectedCourse?.id === courseId) {
        setSelectedCourse(catalogCourses[0] || null)
        setCourseStructure(null)
        setSelectedLesson(null)
      }
    }, 'Курс удален.')
  }

  async function handleCreateCategory(event) {
    event.preventDefault()
    await runTask(async () => {
      await api.createCategory(categoryForm)
      const categoriesData = await api.getCategories()
      setCategories(categoriesData || [])
      setCategoryForm(defaultCategory)
    }, 'Категория создана.')
  }

  async function handleModuleSubmit(event, courseId) {
    event.preventDefault()
    const draft = moduleDrafts[courseId] || defaultModule
    await runTask(async () => {
      await api.createModule(courseId, {
        title: draft.title,
        order_index: Number(draft.order_index),
      })
      const structure = await api.getCourseStructure(courseId, true)
      setCourseStructure(structure)
      setModuleDrafts((current) => ({ ...current, [courseId]: defaultModule }))
    }, 'Модуль создан.')
  }

  async function handleLessonSubmit(event, moduleId) {
    event.preventDefault()
    const draft = lessonDrafts[moduleId] || defaultLesson
    await runTask(async () => {
      await api.createLesson(moduleId, {
        title: draft.title,
        content_text: draft.content_text,
        order_index: Number(draft.order_index),
      })
      if (selectedCourse) {
        const structure = await api.getCourseStructure(selectedCourse.id, true)
        setCourseStructure(structure)
      }
      setLessonDrafts((current) => ({ ...current, [moduleId]: defaultLesson }))
    }, 'Урок создан.')
  }

  async function handleDeleteModule(moduleId) {
    await runTask(async () => {
      await api.deleteModule(moduleId)
      if (selectedCourse) {
        const structure = await api.getCourseStructure(selectedCourse.id, true)
        setCourseStructure(structure)
      }
    }, 'Модуль удален.')
  }

  async function handleUpdateModule(event, moduleId) {
    event.preventDefault()
    const draft = moduleEditDrafts[moduleId]
    if (!draft) return

    await runTask(async () => {
      await api.updateModule(moduleId, {
        title: draft.title,
        order_index: Number(draft.order_index),
      })
      if (selectedCourse) {
        const structure = await api.getCourseStructure(selectedCourse.id, true)
        setCourseStructure(structure)
      }
      setEditingModuleId(null)
    }, 'Модуль обновлен.')
  }

  async function handleDeleteLesson(lessonId) {
    await runTask(async () => {
      await api.deleteLesson(lessonId)
      if (selectedCourse) {
        const structure = await api.getCourseStructure(selectedCourse.id, true)
        setCourseStructure(structure)
      }
      if (selectedLesson?.id === lessonId) {
        setSelectedLesson(null)
      }
    }, 'Урок удален.')
  }

  async function handleStartLessonEdit(lesson) {
    await runTask(async () => {
      const fullLesson = await api.getLesson(lesson.id)
      setLessonEditDrafts((current) => ({
        ...current,
        [lesson.id]: {
          title: fullLesson.title,
          content_text: fullLesson.content_text || '',
          order_index: fullLesson.order_index || 1,
        },
      }))
      setEditingLessonId(lesson.id)
    })
  }

  async function handleUpdateLesson(event, lessonId) {
    event.preventDefault()
    const draft = lessonEditDrafts[lessonId]
    if (!draft) return

    await runTask(async () => {
      await api.updateLesson(lessonId, {
        title: draft.title,
        content_text: draft.content_text,
        order_index: Number(draft.order_index),
      })
      if (selectedCourse) {
        const structure = await api.getCourseStructure(selectedCourse.id, true)
        setCourseStructure(structure)
      }
      if (selectedLesson?.id === lessonId) {
        const refreshedLesson = await api.getLesson(lessonId)
        setSelectedLesson(refreshedLesson)
      }
      setEditingLessonId(null)
    }, 'Урок обновлен.')
  }

  function startModuleEdit(module) {
    setModuleEditDrafts((current) => ({
      ...current,
      [module.id]: {
        title: module.title,
        order_index: module.order_index,
      },
    }))
    setEditingModuleId(module.id)
  }

  function startCourseEdit(course) {
    setEditingCourseId(course.id)
    setCourseForm({
      category_id: String(course.category_id),
      title: course.title,
      description: course.description,
      complexity: course.complexity || 'beginner',
      cover_url: course.cover_url || '',
    })
  }

  const homeStats = [
    { label: 'курсов в каталоге', value: String(courses.length).padStart(2, '0'), accent: 'cyan' },
    { label: 'категорий', value: String(categories.length).padStart(2, '0'), accent: 'green' },
    { label: 'моих записей', value: String(myCourses.length).padStart(2, '0'), accent: 'violet' },
  ]

  const featuredCourses = filteredCourses.slice(0, 4)

  function renderHome() {
    return (
      <div className="page-grid">
        <section className="home-hero">
          <div className="home-copy">
            <p className="eyebrow">Платформа SkillLvlUp</p>
            <h1>Современная образовательная платформа для преподавателей и студентов.</h1>
            <p className="hero-body">
              Изучайте каталог, записывайтесь на курсы, проходите уроки, отслеживайте прогресс, выгружайте отчеты
              и управляйте контентом из отдельной авторской зоны.
            </p>
            <div className="cta-row">
              <button type="button" className="primary-button" onClick={() => navigate('/catalog')}>
                <Icon name="search" />
                <span>Смотреть курсы</span>
              </button>
              <button type="button" className="secondary-button" onClick={() => navigate(token ? '/learn' : '/auth')}>
                <Icon name="book" />
                <span>{token ? 'Продолжить обучение' : 'Войти'}</span>
              </button>
            </div>
            <div className="stats-row">
              {homeStats.map((item) => (
                <StatCard key={item.label} {...item} />
              ))}
            </div>
          </div>
          <div className="home-media">
            <img src={heroImage} alt="Team discussing a learning product" />
          </div>
        </section>

        <section className="page-section">
          <SectionHeading
            eyebrow="Возможности"
            title="Платформа для вашего развития"
            body="Учитесь у лучших авторов, проходите интерактивные курсы и создавайте собственные обучающие программы."
          />
          <div className="feature-grid">
            {[
              ['Страница каталога', 'Фильтры, выразительные карточки курсов и более сильная панель деталей.'],
              ['Страница обучения', 'Прогресс, чтение уроков и более чистая карта курса.'],
              ['Страница студии', 'Отдельное рабочее пространство для авторских действий.'],
              ['Страница входа', 'Логин, регистрация и восстановление без большого hero-изображения.'],
            ].map(([title, body]) => (
              <article key={title} className="feature-card">
                <h3>{title}</h3>
                <p>{body}</p>
              </article>
            ))}
          </div>
        </section>

        <section className="page-section">
          <SectionHeading
            eyebrow="Подборка"
            title="Популярные курсы"
            actions={
              <button type="button" className="secondary-button" onClick={() => navigate('/catalog')}>
                <span>Открыть каталог</span>
                <Icon name="arrowRight" />
              </button>
            }
          />
          <div className="course-grid home-grid">
            {featuredCourses.map((course) => (
              <article key={course.id} className="course-card" onClick={() => handleSelectCourse(course).then(() => navigate('/catalog'))}>
                <img src={normalizeCourseCover(course)} alt={course.title} />
                <div className="course-card-body">
                  <div className="pill-row">
                    <span className="pill">{course.complexity || 'mixed'}</span>
                    <span className="pill muted">{course.enrollment_count} записались</span>
                  </div>
                  <h3>{course.title}</h3>
                  <p>{course.description || 'Описание пока не добавлено.'}</p>
                </div>
              </article>
            ))}
          </div>
        </section>
      </div>
    )
  }

  function renderCatalog() {
    return (
      <div className="page-grid">
        <section className="page-section">
          <SectionHeading
            eyebrow="Каталог"
            title="Поиск по темам и уровню сложности"
            body="Эта страница теперь сосредоточена только на поиске курсов, а детали курса остаются рядом, не смешиваясь с входом и настройками профиля."
          />

          <div className="toolbar-card">
            <input
              value={filters.search}
              onChange={(event) => setFilters((current) => ({ ...current, search: event.target.value }))}
              placeholder="Поиск по курсам"
            />
            <select
              value={filters.category_id}
              onChange={(event) => setFilters((current) => ({ ...current, category_id: event.target.value }))}
            >
              <option value="">Все категории</option>
              {categories.map((category) => (
                <option key={category.id} value={category.id}>
                  {category.name}
                </option>
              ))}
            </select>
            <select
              value={filters.complexity}
              onChange={(event) => setFilters((current) => ({ ...current, complexity: event.target.value }))}
            >
              {complexityOptions.map((option) => (
                <option key={option.label} value={option.value}>
                  {option.label}
                </option>
              ))}
            </select>
            <button type="button" className="secondary-button" onClick={() => void loadCourses()}>
              Обновить
            </button>
          </div>

          <div className="catalog-layout-switch">
            {selectedCourse ? (
              <div className="course-detail-view">
                <button type="button" className="ghost-button" onClick={() => setSelectedCourse(null)} style={{ marginBottom: '1rem', width: 'auto', padding: '0 1rem' }}>
                  <span style={{ display: 'inline-block', transform: 'rotate(180deg)' }}><Icon name="arrowRight" /></span>
                    <span style={{ marginLeft: '0.5rem' }}>Назад к каталогу</span>
                </button>
                <div className="detail-panel">
                  <div className="detail-cover">
                    <img src={normalizeCourseCover(selectedCourse)} alt={selectedCourse.title} />
                  </div>
                  <div className="detail-copy">
                    <div className="pill-row">
                      <span className="pill">{selectedCourse.complexity || 'mixed'}</span>
                      <span className="pill muted">Создан {formatDate(selectedCourse.created_at)}</span>
                    </div>
                    <h3>{selectedCourse.title}</h3>
                    <p>{selectedCourse.description || 'The author has not written a summary yet.'}</p>
                    <div className="author-row">
                      <div className="avatar-shell">
                        <img
                          src={publicAuthor?.avatar_url || `https://api.dicebear.com/9.x/adventurer/svg?seed=${publicAuthor?.name || 'Author'}`}
                          alt={publicAuthor?.name || 'Автор'}
                        />
                      </div>
                      <div style={{ display: 'grid' }}>
                        <strong>{publicAuthor?.name || `Автор #${selectedCourse.author_id}`}</strong>
                        {publicAuthor?.email ? (
                          <a href={`mailto:${publicAuthor.email}`} style={{ color: '#8ca2c0', textDecoration: 'none' }}>Связаться с автором</a>
                        ) : (
                          <span style={{ color: '#8ca2c0' }}>Преподаватель курса</span>
                        )}
                      </div>
                    </div>
                    <div className="cta-row">
                      <button type="button" className="primary-button" onClick={handleEnroll} disabled={!token}>
                        <Icon name="plus" />
                        <span>Записаться</span>
                      </button>
                      <button type="button" className="secondary-button" onClick={() => navigate('/learn')}>
                        <Icon name="book" />
                        <span>Перейти к обучению</span>
                      </button>
                    </div>
                  </div>
                  <div className="outline-list">
                    {(courseStructure?.modules || []).map((module) => (
                      <section key={module.id} className="outline-module">
                        <header>
                          <strong>{module.title}</strong>
                          <small>{(module.lessons || []).length} уроков</small>
                        </header>
                        {(module.lessons || []).map((lesson) => (
                          <button
                            key={lesson.id}
                            type="button"
                            className="outline-lesson"
                            onClick={() => handleOpenLesson(lesson.id)}
                            disabled={!token}
                          >
                            <span>{lesson.title}</span>
                            {lesson.is_completed ? (
                              <span className="completed-mark">
                                <Icon name="check" />
                              </span>
                            ) : null}
                          </button>
                        ))}
                      </section>
                    ))}
                                      </div>
                </div>
              </div>
            ) : (
              <div className="course-grid">
                {filteredCourses.map((course) => (
                  <article
                    key={course.id}
                    className="course-card"
                    onClick={() => handleSelectCourse(course)}
                  >
                    <img src={normalizeCourseCover(course)} alt={course.title} />
                    <div className="course-card-body">
                      <div className="pill-row">
                        <span className="pill">{course.complexity || 'mixed'}</span>
                        <span className="pill muted">{course.enrollment_count} записались</span>
                      </div>
                      <h3>{course.title}</h3>
                      <p>{course.description || 'Описание пока не добавлено.'}</p>
                    </div>
                  </article>
                ))}
              </div>
            )}
          </div>
        </section>
      </div>
    )
  }

  function renderLearn() {
    return (
      <div className="page-grid">
        <section className="page-section">
          <SectionHeading
            eyebrow="Обучение"
            title="Твои курсы и активный урок"
            body="Эта страница посвящена учебному процессу: прогрессу, навигации по урокам и выгрузке отчета."
            actions={
              <button type="button" className="secondary-button" onClick={handleExportReport} disabled={!token}>
                <Icon name="download" />
                <span>Выгрузить XLSX</span>
              </button>
            }
          />

          <div className="my-courses-band">
            {myCourses.length ? (
              myCourses.map((course) => (
                <article key={course.id} className="progress-card">
                  <img src={normalizeCourseCover(course)} alt={course.title} />
                  <div className="progress-copy">
                    <h3>{course.title}</h3>
                    <p>
                      {course.progress?.completed_lessons || 0}/{course.progress?.total_lessons || 0} уроков завершено
                    </p>
                    <div className="progress-bar">
                      <span style={{ width: `${course.progress?.percentage || 0}%` }} />
                    </div>
                  </div>
                  <button type="button" className="ghost-button" onClick={() => handleSelectCourse(course)} title="Открыть">
                    <Icon name="arrowRight" />
                  </button>
                </article>
              ))
            ) : (
              <div className="empty-state">Запишитесь на курс, чтобы начать обучение.</div>
            )}
          </div>

          <div className="lesson-layout">
            <aside className="lesson-sidebar">
              <h3>Карта курса</h3>
              {(courseStructure?.modules || []).map((module) => (
                <div key={module.id} className="lesson-group">
                  <strong>{module.title}</strong>
                  {(module.lessons || []).map((lesson) => (
                    <button key={lesson.id} type="button" onClick={() => handleOpenLesson(lesson.id)}>
                      <span>{lesson.title}</span>
                      {lesson.is_completed ? <Icon name="check" /> : null}
                    </button>
                  ))}
                </div>
              ))}
            </aside>

            <article className="lesson-reader">
              {selectedLesson ? (
                <>
                  <div className="reader-head">
                    <div>
                      <p className="eyebrow">Урок</p>
                      <h3>{selectedLesson.title}</h3>
                    </div>
                    <button type="button" className="primary-button" onClick={handleCompleteLesson}>
                      <Icon name="check" />
                      <span>Завершить урок</span>
                    </button>
                  </div>
                  <div
                    className="markdown-body"
                    dangerouslySetInnerHTML={{ __html: markdownToHtml(selectedLesson.content_text) }}
                  />
                </>
              ) : (
                <div className="empty-state">Выберите урок из списка, чтобы начать обучение.</div>
              )}
            </article>
          </div>
        </section>
      </div>
    )
  }

  function renderStudio() {
    return (
      <div className="page-grid">
        <section className="page-section">
          <SectionHeading
            eyebrow="Студия"
            title="Рабочее пространство автора"
            body="Управление курсами, модулями и уроками."
          />

          <div className="studio-layout">
            <form className="editor-form" onSubmit={handleCreateOrUpdateCourse}>
              <div className="form-header">
                <h3>{editingCourseId ? 'Редактирование курса' : 'Новый курс'}</h3>
                {editingCourseId ? (
                  <button
                    type="button"
                    className="ghost-button"
                    onClick={() => {
                      setEditingCourseId(null)
                      setCourseForm(defaultCourse)
                    }}
                    title="Отменить редактирование"
                  >
                    <Icon name="trash" />
                  </button>
                ) : null}
              </div>

              <label>
                  <span>Категория</span>
                <select
                  required
                  value={courseForm.category_id}
                  onChange={(event) => setCourseForm((current) => ({ ...current, category_id: event.target.value }))}
                >
                  <option value="">Выбери категорию</option>
                  {categories.map((category) => (
                    <option key={category.id} value={category.id}>
                      {category.name}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                <span>Название</span>
                <input
                  required
                  value={courseForm.title}
                  onChange={(event) => setCourseForm((current) => ({ ...current, title: event.target.value }))}
                />
              </label>
              <label>
                <span>Сложность</span>
                <select
                  value={courseForm.complexity}
                  onChange={(event) => setCourseForm((current) => ({ ...current, complexity: event.target.value }))}
                >
                  {studioComplexityOptions.map((option) => (
                    <option key={option} value={option}>
                      {option}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                <span>URL обложки</span>
                <input
                  value={courseForm.cover_url}
                  onChange={(event) => setCourseForm((current) => ({ ...current, cover_url: event.target.value }))}
                  placeholder="https://..."
                />
              </label>
              <label>
                <span>Описание</span>
                <textarea
                  rows="5"
                  value={courseForm.description}
                  onChange={(event) => setCourseForm((current) => ({ ...current, description: event.target.value }))}
                />
              </label>
              <button type="submit" className="primary-button" disabled={!token}>
                <Icon name="plus" />
                <span>{editingCourseId ? 'Сохранить курс' : 'Создать курс'}</span>
              </button>
            </form>

            <form className="editor-form compact" onSubmit={handleCreateCategory}>
              <div className="form-header">
                <h3>Новая категория</h3>
              </div>
              <label>
                <span>Название</span>
                <input
                  required
                  value={categoryForm.name}
                  onChange={(event) => setCategoryForm((current) => ({ ...current, name: event.target.value }))}
                />
              </label>
              <label>
                <span>Описание</span>
                <textarea
                  rows="4"
                  value={categoryForm.description}
                  onChange={(event) => setCategoryForm((current) => ({ ...current, description: event.target.value }))}
                />
              </label>
              <button type="submit" className="secondary-button" disabled={!token}>
                <Icon name="plus" />
                <span>Добавить категорию</span>
              </button>
            </form>

            <div className="studio-list">
              {createdCourses.map((course) => (
                <article key={course.id} className="studio-course">
                  <header>
                    <div>
                      <p className="eyebrow">{course.complexity}</p>
                      <h3>{course.title}</h3>
                    </div>
                    <div className="icon-actions">
                        <button type="button" className="ghost-button" onClick={() => startCourseEdit(course)} title="Редактировать курс">
                        <Icon name="edit" />
                      </button>
                        <button type="button" className="ghost-button" onClick={() => handleDeleteCourse(course.id)} title="Удалить курс">
                        <Icon name="trash" />
                      </button>
                        <button type="button" className="ghost-button" onClick={() => handleSelectCourse(course)} title="Загрузить структуру">
                        <Icon name="arrowRight" />
                      </button>
                    </div>
                  </header>

                  {selectedCourse?.id === course.id && courseStructure ? (
                    <div className="structure-editor">
                      <form className="inline-form" onSubmit={(event) => handleModuleSubmit(event, course.id)}>
                        <input
                            required
                            placeholder="Название нового модуля"
                          value={(moduleDrafts[course.id] || defaultModule).title}
                          onChange={(event) =>
                            setModuleDrafts((current) => ({
                              ...current,
                              [course.id]: {
                                ...(current[course.id] || defaultModule),
                                title: event.target.value,
                              },
                            }))
                          }
                        />
                        <input
                          type="number"
                          min="1"
                          value={(moduleDrafts[course.id] || defaultModule).order_index}
                          onChange={(event) =>
                            setModuleDrafts((current) => ({
                              ...current,
                              [course.id]: {
                                ...(current[course.id] || defaultModule),
                                order_index: event.target.value,
                              },
                            }))
                          }
                        />
                        <button type="submit" className="secondary-button">
                          <Icon name="plus" />
                            <span>Модуль</span>
                        </button>
                      </form>

                      {courseStructure.modules.map((module) => (
                        <section key={module.id} className="module-editor">
                          <header>
                            <div>
                              <strong>{module.title}</strong>
                                <small>({module.order_index})</small>
                              </div>
                            <div className="icon-actions">
                              <button type="button" className="ghost-button" onClick={() => startModuleEdit(module)} title="Редактировать модуль">
                                <Icon name="edit" />
                              </button>
                              <button type="button" className="ghost-button" onClick={() => handleDeleteModule(module.id)} title="Удалить модуль">
                                <Icon name="trash" />
                              </button>
                            </div>
                          </header>

                          {editingModuleId === module.id ? (
                            <form className="inline-form edit-form" onSubmit={(event) => handleUpdateModule(event, module.id)}>
                              <input
                                required
                                placeholder="Название модуля"
                                value={(moduleEditDrafts[module.id] || defaultModuleEdit).title}
                                onChange={(event) =>
                                  setModuleEditDrafts((current) => ({
                                    ...current,
                                    [module.id]: {
                                      ...(current[module.id] || defaultModuleEdit),
                                      title: event.target.value,
                                    },
                                  }))
                                }
                              />
                              <input
                                type="number"
                                min="1"
                                value={(moduleEditDrafts[module.id] || defaultModuleEdit).order_index}
                                onChange={(event) =>
                                  setModuleEditDrafts((current) => ({
                                    ...current,
                                    [module.id]: {
                                      ...(current[module.id] || defaultModuleEdit),
                                      order_index: event.target.value,
                                    },
                                  }))
                                }
                              />
                              <button type="submit" className="secondary-button">
                                <Icon name="check" />
                                <span>Сохранить</span>
                              </button>
                              <button type="button" className="ghost-button" onClick={() => setEditingModuleId(null)} title="Отменить">
                                <Icon name="trash" />
                              </button>
                            </form>
                          ) : null}

                          <form className="lesson-composer" onSubmit={(event) => handleLessonSubmit(event, module.id)}>
                            <input
                              required
                              placeholder="Название урока"
                              value={(lessonDrafts[module.id] || defaultLesson).title}
                              onChange={(event) =>
                                setLessonDrafts((current) => ({
                                  ...current,
                                  [module.id]: {
                                    ...(current[module.id] || defaultLesson),
                                    title: event.target.value,
                                  },
                                }))
                              }
                            />
                            <input
                              type="number"
                              min="1"
                              value={(lessonDrafts[module.id] || defaultLesson).order_index}
                              onChange={(event) =>
                                setLessonDrafts((current) => ({
                                  ...current,
                                  [module.id]: {
                                    ...(current[module.id] || defaultLesson),
                                    order_index: event.target.value,
                                  },
                                }))
                              }
                            />
                            <textarea
                              rows="4"
                              placeholder="Markdown урока"
                              value={(lessonDrafts[module.id] || defaultLesson).content_text}
                              onChange={(event) =>
                                setLessonDrafts((current) => ({
                                  ...current,
                                  [module.id]: {
                                    ...(current[module.id] || defaultLesson),
                                    content_text: event.target.value,
                                  },
                                }))
                              }
                            />
                            <button type="submit" className="secondary-button">
                              <Icon name="plus" />
                              <span>Урок</span>
                            </button>
                          </form>

                          <div className="lesson-chip-list">
                            {(module.lessons || []).map((lesson) => (
                              <div key={lesson.id} className="lesson-card">
                                {editingLessonId === lesson.id ? (
                                  <form className="lesson-edit-form" onSubmit={(event) => handleUpdateLesson(event, lesson.id)}>
                                    <div className="lesson-edit-grid">
                                      <input
                                        placeholder="Название урока"
                                        value={(lessonEditDrafts[lesson.id] || defaultLessonEdit).title}
                                        onChange={(event) =>
                                          setLessonEditDrafts((current) => ({
                                            ...current,
                                            [lesson.id]: {
                                              ...(current[lesson.id] || defaultLessonEdit),
                                              title: event.target.value,
                                            },
                                          }))
                                        }
                                      />
                                      <input
                                        type="number"
                                        min="1"
                                        value={(lessonEditDrafts[lesson.id] || defaultLessonEdit).order_index}
                                        onChange={(event) =>
                                          setLessonEditDrafts((current) => ({
                                            ...current,
                                            [lesson.id]: {
                                              ...(current[lesson.id] || defaultLessonEdit),
                                              order_index: event.target.value,
                                            },
                                          }))
                                        }
                                      />
                                    </div>
                                    <textarea
                                      rows="4"
                                      placeholder="Markdown урока"
                                      value={(lessonEditDrafts[lesson.id] || defaultLessonEdit).content_text}
                                      onChange={(event) =>
                                        setLessonEditDrafts((current) => ({
                                          ...current,
                                          [lesson.id]: {
                                            ...(current[lesson.id] || defaultLessonEdit),
                                            content_text: event.target.value,
                                          },
                                        }))
                                      }
                                    />
                                    <div className="icon-actions">
                                      <button type="submit" className="secondary-button">
                                        <Icon name="check" />
                                        <span>Сохранить</span>
                                      </button>
                                      <button type="button" className="ghost-button" onClick={() => setEditingLessonId(null)} title="Отменить">
                                        <Icon name="trash" />
                                      </button>
                                    </div>
                                  </form>
                                ) : (
                                  <div className="lesson-chip">
                                    <button type="button" onClick={() => handleOpenLesson(lesson.id)}>
                                      {lesson.title}
                                    </button>
                                    <div className="icon-actions">
                                      <button type="button" className="ghost-button" onClick={() => void handleStartLessonEdit(lesson)} title="Редактировать урок">
                                        <Icon name="edit" />
                                      </button>
                                      <button type="button" className="ghost-button" onClick={() => handleDeleteLesson(lesson.id)} title="Удалить урок">
                                        <Icon name="trash" />
                                      </button>
                                    </div>
                                  </div>
                                )}
                              </div>
                            ))}
                          </div>
                        </section>
                      ))}
                    </div>
                  ) : null}
                </article>
              ))}

              {!createdCourses.length && <div className="empty-state">Создайте свой первый курс, чтобы начать преподавать.</div>}
            </div>
          </div>
        </section>
      </div>
    )
  }

  function renderProfile() {
    return (
      <div className="page-grid">
        <section className="page-section">
          <SectionHeading
            eyebrow="Профиль"
            title="Настройки аккаунта и личные данные"
            body="Управление личными данными."
          />

          <div className="profile-layout">
            <section className="profile-card">
              {profile ? (
                <>
                  <div className="profile-head">
                    <img src={profile.avatar_url || `https://api.dicebear.com/9.x/adventurer/svg?seed=${profile.name || 'User'}`} alt={profile.name} />
                    <div style={{ display: 'grid' }}>
                      <p className="eyebrow">Ваш профиль</p>
                      <h3 style={{ margin: 0 }}>{profile.name}</h3>
                      <span>{profile.email}</span>
                    </div>
                  </div>

                  <form className="editor-form profile-editor" onSubmit={handleProfileSave}>
                    <label>
                      <span>Имя</span>
                      <input
                        value={profileForm.name}
                        onChange={(event) => setProfileForm((current) => ({ ...current, name: event.target.value }))}
                      />
                    </label>
                    <label>
                      <span>URL аватара</span>
                      <input
                        value={profileForm.avatar_url}
                        onChange={(event) =>
                          setProfileForm((current) => ({ ...current, avatar_url: event.target.value }))
                        }
                      />
                    </label>
                    <label>
                      <span>Предпочтения</span>
                      <input
                        value={profileForm.preferences}
                        onChange={(event) =>
                          setProfileForm((current) => ({ ...current, preferences: event.target.value }))
                        }
                      />
                    </label>
                    <div className="cta-row">
                      <button type="submit" className="primary-button">
                        <Icon name="edit" />
                        <span>Сохранить профиль</span>
                      </button>
                      <button type="button" className="secondary-button danger" onClick={handleDeleteProfile}>
                        <Icon name="trash" />
                        <span>Удалить профиль</span>
                      </button>
                    </div>
                  </form>
                </>
              ) : (
                <div className="empty-state">
                  Пожалуйста, войдите в аккаунт для просмотра профиля.
                </div>
              )}
            </section>

            <aside className="info-panel">
              <h3>Сводка</h3>
              <button type="button" className="secondary-button" onClick={() => void loadCatalog()}>
                Обновить данные
              </button>
              <div className="info-list">
                <div>
                  <small>Каталог</small>
                  <strong>{courses.length} курсов</strong>
                </div>
                <div>
                  <small>Категории</small>
                  <strong>{categories.length}</strong>
                </div>
                <div>
                  <small>Записи</small>
                  <strong>{myCourses.length}</strong>
                </div>
              </div>
            </aside>
          </div>
        </section>
      </div>
    )
  }

  function renderAuth() {
    return (
      <div className="auth-page">
        <section className="auth-shell">
          <div className="auth-intro">
            <p className="eyebrow">Доступ</p>
            <h1>{authMode === 'register' ? 'Создай учебный аккаунт' : authMode === 'reset' ? 'Восстанови доступ' : 'С возвращением'}</h1>
            <p className="section-body">
              Войдите или зарегистрируйтесь, чтобы получить полный доступ к платформе.
            </p>
          </div>

          <section className="auth-card solo">
            <div className="segmented">
              {[
                    ['login', 'Вход'],
                    ['register', 'Регистрация'],
                    ['reset', 'Сброс'],
              ].map(([value, label]) => (
                <button
                  key={value}
                  type="button"
                  className={authMode === value ? 'active' : ''}
                  onClick={() => setAuthMode(value)}
                >
                  {label}
                </button>
              ))}
            </div>

            {authMode === 'login' && (
              <form className="auth-form" onSubmit={handleLogin}>
                <input
                  type="email"
                  required
                  placeholder="Почта"
                  value={loginForm.email}
                  onChange={(event) => setLoginForm((current) => ({ ...current, email: event.target.value }))}
                />
                <input
                  type="password"
                  required
                  placeholder="Пароль"
                  value={loginForm.password}
                  onChange={(event) => setLoginForm((current) => ({ ...current, password: event.target.value }))}
                />
                <button type="submit" className="primary-button">
                  <Icon name="user" />
                  <span>Войти</span>
                </button>
              </form>
            )}

            {authMode === 'register' && (
              <form className="auth-form" onSubmit={handleRegister}>
                {[
                      ['name', 'Имя', 'text'],
                      ['email', 'Почта', 'email'],
                      ['password', 'Пароль', 'password'],
                      ['avatar_url', 'URL аватара', 'url'],
                      ['preferences', 'Предпочтения через запятую', 'text'],
                      ['secret_question', 'Секретный вопрос', 'text'],
                      ['secret_answer', 'Секретный ответ', 'text'],
                ].map(([field, placeholder, type]) => (
                  <input
                    key={field}
                    type={type}
                    required={field !== 'avatar_url' && field !== 'preferences'}
                    placeholder={placeholder}
                    value={registerForm[field]}
                    onChange={(event) => setRegisterForm((current) => ({ ...current, [field]: event.target.value }))}
                  />
                ))}
                <button type="submit" className="primary-button">
                  <Icon name="plus" />
                  <span>Создать аккаунт</span>
                </button>
              </form>
            )}

            {authMode === 'reset' && (
              <form className="auth-form" onSubmit={handleResetPassword}>
                <input
                  type="email"
                  required
                  placeholder="Почта"
                  value={resetForm.email}
                  onChange={(event) => setResetForm((current) => ({ ...current, email: event.target.value }))}
                />
                <button type="button" className="secondary-button" onClick={handleLoadSecretQuestion}>
                  <Icon name="search" />
                  <span>Получить вопрос</span>
                </button>
                <input
                  required
                  placeholder="Секретный ответ"
                  value={resetForm.secret_answer}
                  onChange={(event) => setResetForm((current) => ({ ...current, secret_answer: event.target.value }))}
                />
                <input
                  type="password"
                  required
                  placeholder="Новый пароль"
                  value={resetForm.new_password}
                  onChange={(event) => setResetForm((current) => ({ ...current, new_password: event.target.value }))}
                />
                <button type="submit" className="primary-button">
                  <Icon name="check" />
                  <span>Сбросить пароль</span>
                </button>
              </form>
            )}
          </section>
        </section>
      </div>
    )
  }

  function renderPage() {
    switch (route) {
      case '/catalog':
        return renderCatalog()
      case '/learn':
        return renderLearn()
      case '/studio':
        return renderStudio()
      case '/profile':
        return renderProfile()
      case '/auth':
        return renderAuth()
      default:
        return renderHome()
    }
  }

  return (
    <div className="app-shell">
      <header className="topbar">
        <button type="button" className="brand-link" onClick={() => navigate('/')}>
          <span className="brand-mark">
            <Icon name="spark" />
          </span>
          <span className="brand-copy">
            <strong>SkillLvlUp</strong>
          </span>
        </button>

        <nav className="topnav">
          {navItems.map((item) => (
            <button
              key={item.path}
              type="button"
              className={`topnav-link ${route === item.path ? 'active' : ''}`}
              onClick={() => navigate(item.path)}
            >
              <Icon name={item.icon} />
              <span>{item.label}</span>
            </button>
          ))}
        </nav>

        <div className="topbar-actions">
          {token ? (
            <>
              <button type="button" className="secondary-button compact-button" onClick={() => navigate('/profile')} style={{ gap: '0.5rem', paddingLeft: '0.4rem' }}>
                {profile && (
                  <img 
                    src={profile?.avatar_url || `https://api.dicebear.com/9.x/adventurer/svg?seed=${profile?.name || 'User'}`} 
                    alt="Аватар" 
                    style={{ width: '1.6rem', height: '1.6rem', borderRadius: '50%', objectFit: 'cover' }} 
                  />
                )}
                {profile?.name || 'Профиль'}
              </button>
              <button type="button" className="ghost-button" onClick={handleLogout} title="Выйти">
                <Icon name="logout" />
              </button>
            </>
          ) : null}
        </div>
      </header>

      <main className="main-stage">
        {(message || error) && (
          <div className={`flash ${error ? 'error' : 'success'}`}>
            <span className="flash-icon">{error ? '!' : 'OK'}</span>
            <p>{error || message}</p>
          </div>
        )}

        {loading && <div className="loading-bar" />}

        {renderPage()}
      </main>
    </div>
  )
}

export default App
