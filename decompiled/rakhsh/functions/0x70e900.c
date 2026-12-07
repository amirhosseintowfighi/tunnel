// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.(*batchUDPConn).Close
// address: 0x70e900
// body: available
// range: 0x70e900-0x70eaae inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a626b0 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/udp_batch_linux.go:98
   Golang stacktrace signature: func pxcloud-next/internal/carrier.(*batchUDPConn).Close(8) ???
   Golang signature [from_rtti_method]: func (*batchUDPConn) Close() error
   Golang method in type {@address 00813ea0 *carrier.batchUDPConn} */

error pxcloud-next/internal/carrier::pxcloud_next_internal_carrier___batchUDPConn__Close
                (pxcloud_next_internal_carrier_batchUDPConn *self)

{
  uint32 uVar1;
  uint64 val;
  uint64 val_00;
  uint64 val_01;
  internal_abi_Type *piVar2;
  undefined8 uVar3;
  error eVar4;
  pxcloud_next_internal_carrier_batchUDPConn *self_spill;
  internal_abi_Type *local_78;
  unsafe_Pointer pvStack_70;
  internal_abi_Type *local_68;
  unsafe_Pointer pvStack_60;
  internal_abi_Type *local_58;
  unsafe_Pointer pvStack_50;
  internal_abi_Type *local_48;
  unsafe_Pointer pvStack_40;
  code *local_38;
  undefined *local_30;
  undefined8 local_28;
  internal_abi_Type **local_20;
  undefined8 local_18;
  undefined8 local_10;
  
  piVar2 = (internal_abi_Type *)0x0;
  uVar3 = 0;
  while (&local_48 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  LOCK();
  uVar1 = (self->closed).v;
  (self->closed).v = 1;
  UNLOCK();
  eVar4 = net::net___conn__Close(&self->UDPConn->conn);
  if (uVar1 == 0) {
    val = (self->packets).v;
    val_00 = (self->reorderedBatches).v;
    val_01 = (self->reorderMoves).v;
    local_78 = piVar2;
    pvStack_70 = (unsafe_Pointer)uVar3;
    local_68 = piVar2;
    pvStack_60 = (unsafe_Pointer)uVar3;
    local_58 = piVar2;
    pvStack_50 = (unsafe_Pointer)uVar3;
    local_48 = piVar2;
    pvStack_40 = (unsafe_Pointer)uVar3;
    pvStack_70 = runtime::runtime_convT64((self->calls).v);
    local_78 = &uint64___Uint64_type;
    pvStack_60 = runtime::runtime_convT64(val);
    local_68 = &uint64___Uint64_type;
    pvStack_50 = runtime::runtime_convT64(val_00);
    local_58 = &uint64___Uint64_type;
    pvStack_40 = runtime::runtime_convT64(val_01);
    local_48 = &uint64___Uint64_type;
    local_38 = pxcloud_next_internal_carrier___batchUDPConn__Close_Printf_func1;
    local_28 = 0x4e;
    local_30 = &DAT_008363fd;
    local_18 = 4;
    local_10 = 4;
    local_20 = &local_78;
    log::log___Logger__output(DAT_00b33da0);
  }
  return eVar4;
}

