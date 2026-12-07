export interface ApiResult<T = unknown> {
  code: number
  msg: string
  data: T
}

export interface PageResult<T> {
  list: T[]
  total: number
  page: number
  size: number
}

export interface UserInfo {
  id: number
  username: string
  phone: string
  nickname: string
  role: number
  status: number
  create_time: string
  update_time: string
}

export interface Scenery {
  id: number
  name: string
  location: string
  description: string
  cover_url: string
  price: number
  stock: number
  status: number
  create_time: string
  update_time: string
}

export interface News {
  id: number
  title: string
  summary: string
  content: string
  cover_url: string
  publish_time: string
  status: number
  create_time: string
  update_time: string
}

export interface Flight {
  id: number
  route: string
  flight_no: string
  airline: string
  depart_time: string
  arrive_time: string
  price: number
  tax: number
  stock: number
  status: number
  create_time: string
  update_time: string
}

export interface Order {
  id: number
  order_no: string
  user_id: number
  order_type: number
  item_id: number
  item_name: string
  traveler_name: string
  id_card: string
  phone: string
  travel_date: string
  amount: number
  status: number
  remark: string
  create_time: string
  update_time: string
}

export interface Feedback {
  id: number
  user_id: number | null
  nickname: string
  content: string
  create_time: string
}

export interface LoginData {
  token: string
  user: UserInfo
}

export interface SearchData {
  scenery: Scenery[]
  news: News[]
}

export interface OrderCreatePayload {
  order_type: number
  item_id: number
  item_name: string
  traveler_name: string
  id_card: string
  phone: string
  travel_date: string
  remark: string
  order_token: string
}
export interface NewsPayload {
  title: string
  summary: string
  content: string
  cover_url: string
  status: number
}

export interface SceneryPayload {
  name: string
  location: string
  description: string
  cover_url: string
  price: number
  stock: number
  status: number
}

export interface FlightPayload {
  route: string
  flight_no: string
  airline: string
  depart_time: string
  arrive_time: string
  price: number
  tax: number
  stock: number
  status: number
}