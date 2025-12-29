wrk.method = "POST"
wrk.headers["Content-Type"] = "application/json"

counter = 0
request = function()
  counter = counter + 1
  local body = string.format('{"name":"User%d","email":"user%d@example.com"}', counter, counter)
  return wrk.format(nil, "/api/users", nil, body)
end
