# Payment worker: hits a bad record after about 35 seconds and exits with an error.
$stdout.sync = true

7.times do |i|
  puts "payments: batch #{i + 1} charged"
  sleep 5
end

warn "payments: bad record, amount is missing"
exit 3
