FROM go-runtime
COPY ./webapp /app/webapp
COPY ./sql /app/sql
COPY ./pkg/*.wasm /app/pkg/
COPY ./pkg/*.js /app/pkg/
COPY iso8583router /app/
EXPOSE 8080
ENTRYPOINT ["/app/iso8583router"]