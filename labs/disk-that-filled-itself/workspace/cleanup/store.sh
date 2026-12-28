# Stands in for the storage provider's client. It is not ours: leave it as it is.
# free_block <id> returns 0 when the provider has freed the block.
free_block() {
    if [ "$1" = blk-01501 ]; then
        echo "store: InternalError while freeing $1" >&2
        return 1
    fi
}
