// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.orderDTLSBatch
// address: 0x70eb20
// body: available
// range: 0x70eb20-0x70ef18 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0070ee69) */
/* Golang function info: {@address 00a62760 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/udp_batch_linux.go:113
   Golang stacktrace signature: func pxcloud-next/internal/carrier.orderDTLSBatch(struct? {8, 8, 8})
   ??? */

int pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_orderDTLSBatch
              (int param_1,uint param_2,undefined8 param_3)

{
  undefined8 *puVar1;
  int iVar2;
  undefined8 *puVar3;
  net_IP self;
  byte bVar4;
  uint uVar5;
  undefined8 uVar6;
  uint uVar7;
  int extraout_RAX;
  char extraout_CL;
  char extraout_CL_00;
  int iVar8;
  undefined8 extraout_RCX;
  int extraout_RBX;
  net_IP *extraout_RBX_00;
  net_IP *pnVar9;
  int iVar10;
  uint extraout_RBX_01;
  undefined1 *puVar11;
  undefined1 *unaff_RBP;
  undefined1 *puVar12;
  uint uVar13;
  int iVar14;
  
  do {
    puVar11 = (undefined1 *)register0x00000020;
    puVar12 = unaff_RBP;
    if (CURRENT_G.stackguard0 < (undefined1 *)((int)register0x00000020 + -0x80)) {
      puVar12 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      puVar11 = (undefined1 *)((int)register0x00000020 + -0x100);
      *(uint *)((int)register0x00000020 + 0x10) = param_2;
      *(int *)((int)register0x00000020 + 8) = param_1;
      uVar7 = 0;
      iVar14 = 0;
      while( true ) {
        if ((int)param_2 <= (int)uVar7) {
          return iVar14;
        }
        if (param_2 <= uVar7) break;
        *(uint *)((int)register0x00000020 + -0xd0) = uVar7;
        *(int *)((int)register0x00000020 + -200) = iVar14;
        *(undefined8 *)((int)register0x00000020 + -0x108) = 0x70eb85;
        pxcloud_next_internal_carrier_dtlsOrderKey(param_1 + uVar7 * 0x58);
        if (extraout_CL == '\0') {
          uVar7 = *(int *)((int)register0x00000020 + -0xd0) + 1;
          iVar14 = *(int *)((int)register0x00000020 + -200);
        }
        else {
          *(int *)((int)register0x00000020 + -0x80) = extraout_RBX;
          iVar8 = *(int *)((int)register0x00000020 + -0xd0);
          uVar5 = iVar8 + 1;
          *(uint *)((int)register0x00000020 + -0xa8) = uVar5;
          uVar7 = uVar5;
          iVar14 = extraout_RBX;
          while( true ) {
            *(uint *)((int)register0x00000020 + -0x88) = uVar7;
            uVar13 = *(uint *)((int)register0x00000020 + 0x10);
            if ((int)uVar13 <= (int)uVar7) break;
            *(undefined8 *)((int)register0x00000020 + -0x108) = 0x70ebff;
            pxcloud_next_internal_carrier_dtlsOrderKey
                      (*(int *)((int)register0x00000020 + 8) + uVar7 * 0x58,iVar14);
            if (extraout_CL_00 == '\0') {
              iVar14 = *(int *)((int)register0x00000020 + -0x80);
              bVar4 = 1;
            }
            else {
              iVar14 = *(int *)((int)register0x00000020 + -0x80);
              if (*(uint8 **)(iVar14 + 0x18) == extraout_RBX_00[1].array) {
                if (*(int *)(iVar14 + 0x28) == extraout_RBX_00[1].cap) {
                  *(net_IP **)((int)register0x00000020 + -0x78) = extraout_RBX_00;
                  iVar2 = extraout_RBX_00[1].len;
                  uVar6 = *(undefined8 *)(iVar14 + 0x20);
                  *(undefined8 *)((int)register0x00000020 + -0x108) = 0x70ec48;
                  bVar4 = runtime::runtime_memequal(iVar2,uVar6);
                  bVar4 = bVar4 ^ 1;
                  pnVar9 = *(net_IP **)((int)register0x00000020 + -0x78);
                  iVar14 = *(int *)((int)register0x00000020 + -0x80);
                }
                else {
                  bVar4 = 1;
                  pnVar9 = extraout_RBX_00;
                }
                if (bVar4 == 0) {
                  self = *pnVar9;
                  *(undefined8 *)((int)register0x00000020 + -0x108) = 0x70ec85;
                  bVar4 = net::net_IP_Equal(self);
                  bVar4 = bVar4 ^ 1;
                  iVar14 = *(int *)((int)register0x00000020 + -0x80);
                }
                else {
                  bVar4 = 1;
                }
              }
              else {
                bVar4 = 1;
              }
            }
            if (bVar4 != 0) {
              uVar5 = *(uint *)((int)register0x00000020 + -0xa8);
              iVar8 = *(int *)((int)register0x00000020 + -0xd0);
              uVar7 = *(uint *)((int)register0x00000020 + -0x88);
              uVar13 = *(uint *)((int)register0x00000020 + 0x10);
              break;
            }
            uVar7 = *(int *)((int)register0x00000020 + -0x88) + 1;
            uVar5 = *(uint *)((int)register0x00000020 + -0xa8);
            iVar8 = *(int *)((int)register0x00000020 + -0xd0);
          }
          iVar14 = *(int *)((int)register0x00000020 + -200);
          while ((int)uVar5 < (int)uVar7) {
            if (uVar13 <= uVar5) {
              *(undefined8 *)((int)register0x00000020 + -0x108) = 0x70eeea;
              runtime::runtime_panicBounds(uVar5,iVar14,iVar8);
              goto LAB_0070eeea;
            }
            *(uint *)((int)register0x00000020 + -0xb0) = uVar5;
            *(int *)((int)register0x00000020 + -0x90) = iVar14;
            *(undefined8 *)((int)register0x00000020 + -0x108) = 0x70ed12;
            uVar6 = pxcloud_next_internal_carrier_dtlsOrderKey
                              (uVar5 * 0x58 + *(int *)((int)register0x00000020 + 8));
            *(undefined8 *)((int)register0x00000020 + -0xc0) = uVar6;
            iVar14 = *(int *)((int)register0x00000020 + -0x90);
            iVar10 = *(int *)((int)register0x00000020 + -0xb0);
            while (iVar8 = *(int *)((int)register0x00000020 + -0xd0), iVar8 < iVar10) {
              *(int *)((int)register0x00000020 + -0xb8) = iVar10;
              *(int *)((int)register0x00000020 + -0x98) = iVar14;
              *(int *)((int)register0x00000020 + -0xa0) = iVar10 * 0x58;
              *(int *)((int)register0x00000020 + -0x68) =
                   iVar10 * 0x58 + *(int *)((int)register0x00000020 + 8) + -0x58;
              *(undefined8 *)((int)register0x00000020 + -0x108) = 0x70edf9;
              uVar7 = pxcloud_next_internal_carrier_dtlsOrderKey();
              if (uVar7 <= *(uint *)((int)register0x00000020 + -0xc0)) {
                iVar14 = *(int *)((int)register0x00000020 + -0x98);
                iVar8 = *(int *)((int)register0x00000020 + -0xd0);
                break;
              }
              puVar1 = (undefined8 *)
                       (*(int *)((int)register0x00000020 + -0xa0) +
                       *(int *)((int)register0x00000020 + 8));
              uVar6 = puVar1[1];
              *(undefined8 *)((int)register0x00000020 + -0x60) = *puVar1;
              *(undefined8 *)((int)register0x00000020 + -0x58) = uVar6;
              uVar6 = puVar1[3];
              *(undefined8 *)((int)register0x00000020 + -0x50) = puVar1[2];
              *(undefined8 *)((int)register0x00000020 + -0x48) = uVar6;
              uVar6 = puVar1[5];
              *(undefined8 *)((int)register0x00000020 + -0x40) = puVar1[4];
              *(undefined8 *)((int)register0x00000020 + -0x38) = uVar6;
              uVar6 = puVar1[7];
              *(undefined8 *)((int)register0x00000020 + -0x30) = puVar1[6];
              *(undefined8 *)((int)register0x00000020 + -0x28) = uVar6;
              uVar6 = puVar1[9];
              *(undefined8 *)((int)register0x00000020 + -0x20) = puVar1[8];
              *(undefined8 *)((int)register0x00000020 + -0x18) = uVar6;
              uVar6 = puVar1[10];
              *(undefined8 *)((int)register0x00000020 + -0x18) = puVar1[9];
              *(undefined8 *)((int)register0x00000020 + -0x10) = uVar6;
              puVar3 = *(undefined8 **)((int)register0x00000020 + -0x68);
              uVar6 = puVar3[1];
              *puVar1 = *puVar3;
              puVar1[1] = uVar6;
              uVar6 = puVar3[3];
              puVar1[2] = puVar3[2];
              puVar1[3] = uVar6;
              uVar6 = puVar3[5];
              puVar1[4] = puVar3[4];
              puVar1[5] = uVar6;
              uVar6 = puVar3[7];
              puVar1[6] = puVar3[6];
              puVar1[7] = uVar6;
              uVar6 = puVar3[9];
              puVar1[8] = puVar3[8];
              puVar1[9] = uVar6;
              uVar6 = puVar3[10];
              puVar1[9] = puVar3[9];
              puVar1[10] = uVar6;
              uVar6 = *(undefined8 *)((int)register0x00000020 + -0x58);
              *puVar3 = *(undefined8 *)((int)register0x00000020 + -0x60);
              puVar3[1] = uVar6;
              uVar6 = *(undefined8 *)((int)register0x00000020 + -0x48);
              puVar3[2] = *(undefined8 *)((int)register0x00000020 + -0x50);
              puVar3[3] = uVar6;
              uVar6 = *(undefined8 *)((int)register0x00000020 + -0x38);
              puVar3[4] = *(undefined8 *)((int)register0x00000020 + -0x40);
              puVar3[5] = uVar6;
              uVar6 = *(undefined8 *)((int)register0x00000020 + -0x28);
              puVar3[6] = *(undefined8 *)((int)register0x00000020 + -0x30);
              puVar3[7] = uVar6;
              uVar6 = *(undefined8 *)((int)register0x00000020 + -0x18);
              puVar3[8] = *(undefined8 *)((int)register0x00000020 + -0x20);
              puVar3[9] = uVar6;
              uVar6 = *(undefined8 *)((int)register0x00000020 + -0x10);
              puVar3[9] = *(undefined8 *)((int)register0x00000020 + -0x18);
              puVar3[10] = uVar6;
              iVar14 = *(int *)((int)register0x00000020 + -0x98) + 1;
              iVar10 = *(int *)((int)register0x00000020 + -0xb8) + -1;
            }
            uVar13 = *(uint *)((int)register0x00000020 + 0x10);
            uVar7 = *(uint *)((int)register0x00000020 + -0x88);
            uVar5 = *(int *)((int)register0x00000020 + -0xb0) + 1;
          }
        }
        param_2 = *(uint *)((int)register0x00000020 + 0x10);
        param_1 = *(int *)((int)register0x00000020 + 8);
      }
LAB_0070eeea:
      *(undefined8 *)((int)register0x00000020 + -0x108) = 0x70eeef;
      runtime::runtime_panicBounds();
      param_1 = extraout_RAX;
      param_3 = extraout_RCX;
      param_2 = extraout_RBX_01;
    }
    *(int *)(puVar11 + 8) = param_1;
    *(uint *)(puVar11 + 0x10) = param_2;
    *(undefined8 *)(puVar11 + 0x18) = param_3;
    *(undefined8 *)(puVar11 + -8) = 0x70ef05;
    runtime::runtime_morestack_noctxt();
    param_1 = *(int *)(puVar11 + 8);
    param_2 = *(uint *)(puVar11 + 0x10);
    param_3 = *(undefined8 *)(puVar11 + 0x18);
    register0x00000020 = (BADSPACEBASE *)puVar11;
    unaff_RBP = puVar12;
  } while( true );
}

